package usecase_test

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const goalID uint = 21

type submitTasks struct {
	application.TaskUnitDirectory
	task              application.TaskRef
	findErr, unitsErr error
	found             [][]uint
}

func (f *submitTasks) FindTask(
	_ context.Context, taskID, userID uint,
) (application.TaskRef, error) {
	f.found = append(f.found, []uint{taskID, userID})

	return f.task, f.findErr
}

func (f *submitTasks) FindTaskUnitIDs(
	_ context.Context, taskID uint,
) (valueobject.UnitIDSet, error) {
	return valueobject.NewUnitIDSet([]uint{taskID + 1, taskID + 2}), f.unitsErr
}

type submitCounts struct {
	total     int
	err       error
	requested []valueobject.UnitIDSet
}

func (f *submitCounts) CountQuestions(_ context.Context, ids valueobject.UnitIDSet) (int, error) {
	f.requested = append(f.requested, ids)

	return f.total, f.err
}

type submitHistories struct {
	repository.QuestionHistoryRepository
	answered int
	err      error
	counted  [][]uint
}

func (f *submitHistories) CountAnsweredByTask(
	_ context.Context, userID, taskID uint,
) (int, error) {
	f.counted = append(f.counted, []uint{userID, taskID})

	return f.answered, f.err
}

// writes は、状態の更新と再評価の呼び出しを順に記録します。
type writes struct {
	db                   *gorm.DB
	calls                []string
	transactions         []gorm.ConnPool
	updateErr, reevalErr error
	progress             valueobject.TaskProgress
	taskID, goalID       uint
}

func (f *writes) record(ctx context.Context, name string) {
	f.calls = append(f.calls, name)
	if inTx(ctx, f.db) {
		f.transactions = append(f.transactions, gormtx.DBFromContext(ctx, f.db).Statement.ConnPool)
	}
}

func (f *writes) UpdateTaskStatus(
	ctx context.Context, taskID uint, progress valueobject.TaskProgress,
) error {
	f.record(ctx, "task")
	f.taskID, f.progress = taskID, progress

	return f.updateErr
}

func (f *writes) ReevaluateGoalStatus(ctx context.Context, goalID uint) error {
	f.record(ctx, "goal")
	f.goalID = goalID

	return f.reevalErr
}

type submitFixture struct {
	tasks     *submitTasks
	counts    *submitCounts
	histories *submitHistories
	writes    *writes
}

func newSubmitFixture(t *testing.T) submitFixture {
	t.Helper()

	return submitFixture{
		tasks:     &submitTasks{task: application.TaskRef{GoalID: new(goalID)}},
		counts:    &submitCounts{total: 3},
		histories: &submitHistories{answered: 1},
		writes:    &writes{db: testdb.Open(t)},
	}
}

func (f submitFixture) execute(t *testing.T) (dto.SubmissionResult, error) {
	t.Helper()

	return usecase.NewSubmitTaskUseCase(
		f.tasks, f.counts, f.histories, service.NewTaskCompletionPolicy(),
		f.writes, f.writes, f.writes.db,
	).Execute(t.Context(), dto.SubmitTaskCommand{UserID: userID, TaskID: taskID})
}

// requireStatusResult は、status を返し、同じ状態でタスクを更新したことを確かめます。
func (f submitFixture) requireStatusResult(
	t *testing.T, status string, progress valueobject.TaskProgress,
) {
	t.Helper()

	result, err := f.execute(t)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if result.Status != status || f.writes.progress != progress {
		t.Errorf("status = %q, progress = %v, want %q", result.Status, f.writes.progress, status)
	}
}

func TestSubmitTaskUseCase_Execute(t *testing.T) {
	t.Run("状態の更新と再評価を呼ぶ", testSubmitWrites)
	t.Run("完了済みでも更新と再評価を呼ぶ", testSubmitCompletedTask)
	t.Run("問題が0件ならcompleted", func(t *testing.T) {
		testSubmitProgress(t, 0, 0, "completed", valueobject.TaskProgressCompleted)
	})
	t.Run("全問解答はcompleted", func(t *testing.T) {
		testSubmitProgress(t, 3, 3, "completed", valueobject.TaskProgressCompleted)
	})
	t.Run("一部解答はin_progress", func(t *testing.T) {
		testSubmitProgress(t, 1, 3, "in_progress", valueobject.TaskProgressInProgress)
	})
	t.Run("未解答はnot_started", func(t *testing.T) {
		testSubmitProgress(t, 0, 3, "not_started", valueobject.TaskProgressNotStarted)
	})
	t.Run("操作者とタスクで件数を数える", testSubmitCounts)
	t.Run("タスクの不存在は404", testSubmitTaskNotFound)
	t.Run("目標が無ければ状態を更新しない", testSubmitWithoutGoal)
	t.Run("状態の更新の失敗では再評価しない", testSubmitUpdateFails)
	t.Run("再評価の失敗はエラー", testSubmitReevaluationFails)
	t.Run("再評価で目標が無い場合は404", testSubmitReevaluationWithoutGoal)
	t.Run("参照の失敗では更新しない", testSubmitReadFailures)
}

func testSubmitWrites(t *testing.T) {
	f := newSubmitFixture(t)
	f.requireStatusResult(t, "in_progress", valueobject.TaskProgressInProgress)

	w := f.writes
	if !slices.Equal(w.calls, []string{"task", "goal"}) || w.taskID != taskID || w.goalID != goalID {
		t.Errorf("calls = %v, taskID = %d, goalID = %d", w.calls, w.taskID, w.goalID)
	}
	if len(w.transactions) != 2 || w.transactions[0] != w.transactions[1] {
		t.Errorf("2つの書き込みが同じトランザクションではありません: %v", w.transactions)
	}
}

func testSubmitCompletedTask(t *testing.T) {
	f := newSubmitFixture(t)
	f.tasks.task.AlreadyCompleted = true
	f.histories.answered = 0

	f.requireStatusResult(t, "completed", valueobject.TaskProgressCompleted)
	if !slices.Equal(f.writes.calls, []string{"task", "goal"}) {
		t.Errorf("calls = %v", f.writes.calls)
	}
}

func testSubmitProgress(
	t *testing.T, answered, total int, status string, progress valueobject.TaskProgress,
) {
	t.Helper()

	f := newSubmitFixture(t)
	f.histories.answered, f.counts.total = answered, total

	f.requireStatusResult(t, status, progress)
}

func testSubmitCounts(t *testing.T) {
	f := newSubmitFixture(t)
	if _, err := f.execute(t); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if len(f.histories.counted) != 1 ||
		!slices.Equal(f.histories.counted[0], []uint{userID, taskID}) ||
		!slices.Equal(f.tasks.found[0], []uint{taskID, userID}) ||
		!slices.Equal(f.counts.requested[0].Slice(), []uint{taskID + 1, taskID + 2}) {
		t.Errorf("件数 = %v, タスク = %v, 単元 = %v",
			f.histories.counted, f.tasks.found, f.counts.requested)
	}
}

func testSubmitTaskNotFound(t *testing.T) {
	f := newSubmitFixture(t)
	f.tasks.findErr = domain.ErrTaskNotFound

	_, err := f.execute(t)
	requireStatus(t, err, domain.ErrTaskNotFound, http.StatusNotFound)
	if len(f.writes.calls) != 0 {
		t.Errorf("calls = %v", f.writes.calls)
	}
}

func testSubmitWithoutGoal(t *testing.T) {
	f := newSubmitFixture(t)
	f.tasks.task.GoalID = nil

	_, err := f.execute(t)
	requireStatus(t, err, domain.ErrGoalNotFound, http.StatusNotFound)
	if len(f.writes.calls) != 0 {
		t.Errorf("calls = %v", f.writes.calls)
	}
}

func testSubmitUpdateFails(t *testing.T) {
	f := newSubmitFixture(t)
	f.writes.updateErr = errors.New("更新に失敗しました")

	_, err := f.execute(t)
	if !errors.Is(err, f.writes.updateErr) || !slices.Equal(f.writes.calls, []string{"task"}) {
		t.Errorf("error = %v, calls = %v", err, f.writes.calls)
	}
}

func testSubmitReevaluationFails(t *testing.T) {
	f := newSubmitFixture(t)
	f.writes.reevalErr = errors.New("再評価に失敗しました")

	if _, err := f.execute(t); !errors.Is(err, f.writes.reevalErr) {
		t.Errorf("Execute() error = %v", err)
	}
}

func testSubmitReevaluationWithoutGoal(t *testing.T) {
	f := newSubmitFixture(t)
	f.writes.reevalErr = domain.ErrGoalNotFound

	_, err := f.execute(t)
	requireStatus(t, err, domain.ErrGoalNotFound, http.StatusNotFound)
}

func testSubmitReadFailures(t *testing.T) {
	cause := errors.New("取得に失敗しました")
	for name, breakIt := range map[string]func(submitFixture){
		"タスク": func(f submitFixture) { f.tasks.findErr = cause },
		"単元":  func(f submitFixture) { f.tasks.unitsErr = cause },
		"問題数": func(f submitFixture) { f.counts.err = cause },
		"件数":  func(f submitFixture) { f.histories.err = cause },
	} {
		f := newSubmitFixture(t)
		breakIt(f)

		if _, err := f.execute(t); !errors.Is(err, cause) || len(f.writes.calls) != 0 {
			t.Errorf("%s: error = %v, calls = %v", name, err, f.writes.calls)
		}
	}
}
