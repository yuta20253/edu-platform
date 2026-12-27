package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// stubTaskDirectory は、決まった状態を返し、呼び出しの引数を記録する TaskDirectory です。
type stubTaskDirectory struct {
	statuses  application.TaskStatusSet
	err       error
	goalIDs   []uint
	forUpdate []bool
}

func (s *stubTaskDirectory) FindTaskStatusesByGoalID(
	_ context.Context, goalID uint, forUpdate bool,
) (application.TaskStatusSet, error) {
	s.goalIDs = append(s.goalIDs, goalID)
	s.forUpdate = append(s.forUpdate, forUpdate)

	return s.statuses, s.err
}

func newReevaluator(db *gorm.DB, tasks application.TaskDirectory) *application.StatusReevaluator {
	return application.NewStatusReevaluator(
		application.NewGoalStore(db), tasks, application.NewGoalStatusPolicy())
}

func TestReevaluateGoalStatus(t *testing.T) {
	t.Run("状態が変わる", assertReevaluateUpdates)
	t.Run("状態が同じなら更新しない", assertReevaluateSkips)
	t.Run("呼び出し側のトランザクションに参加", assertReevaluateJoinsTx)
	t.Run("目標が無ければErrGoalNotFound", assertReevaluateNotFound)
	t.Run("タスクの状態の取得の失敗を返す", assertReevaluateDirectoryError)
}

func assertReevaluateUpdates(t *testing.T) {
	tx := setupTx(t)
	goalID := insertGoalRow(t, tx, insertStudent(t, tx), nil)
	tasks := &stubTaskDirectory{statuses: application.TaskStatusSet{"completed"}}

	got, err := newReevaluator(tx, tasks).ReevaluateGoalStatus(t.Context(), goalID)

	if err != nil || got != application.GoalStatusCompleted {
		t.Fatalf("ReevaluateGoalStatus() = %v, %v, want completed", got, err)
	}
	if row := readGoalRow(t, tx, goalID); row.Status != 2 {
		t.Errorf("status = %d, want 2", row.Status)
	}
	if len(tasks.goalIDs) != 1 || tasks.goalIDs[0] != goalID || tasks.forUpdate[0] {
		t.Errorf("呼び出し = %v・%v, want 目標%dをロックなしで1回", tasks.goalIDs, tasks.forUpdate, goalID)
	}
}

func assertReevaluateSkips(t *testing.T) {
	tx := setupTx(t)
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	goalID := insertGoalRow(t, tx, insertStudent(t, tx),
		map[string]any{"status": 1, "updated_at": past})
	recorded, sqls := recordSQL(tx)
	tasks := &stubTaskDirectory{statuses: application.TaskStatusSet{"in_progress"}}

	got, err := newReevaluator(recorded, tasks).ReevaluateGoalStatus(t.Context(), goalID)

	if err != nil || got != application.GoalStatusInProgress {
		t.Fatalf("ReevaluateGoalStatus() = %v, %v, want in_progress", got, err)
	}
	if n := countContaining(*sqls, "UPDATE"); n != 0 {
		t.Errorf("UPDATE のクエリ = %d回, want 0（%q）", n, *sqls)
	}
	if row := readGoalRow(t, tx, goalID); !row.UpdatedAt.Equal(past) {
		t.Errorf("updated_at = %v, want %v", row.UpdatedAt, past)
	}
}

func assertReevaluateJoinsTx(t *testing.T) {
	db := openGoalDB(t)
	goalID, _ := committedGoal(t, db)
	tasks := &stubTaskDirectory{statuses: application.TaskStatusSet{"completed"}}
	reevaluator := newReevaluator(db, tasks)
	rollback := errors.New("呼び出し側の失敗")

	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, _ *gorm.DB) error {
		if _, err := reevaluator.ReevaluateGoalStatus(ctx, goalID); err != nil {
			return err
		}

		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("RunInTx() error = %v", err)
	}

	if row := readGoalRow(t, db, goalID); row.Status != 0 {
		t.Errorf("status = %d, want 0（巻き戻る）", row.Status)
	}
}

func assertReevaluateNotFound(t *testing.T) {
	tx := setupTx(t)
	tasks := &stubTaskDirectory{}
	goalID := insertGoalRow(t, tx, insertStudent(t, tx), deletedAt())

	_, err := newReevaluator(tx, tasks).ReevaluateGoalStatus(t.Context(), goalID)

	if !errors.Is(err, application.ErrGoalNotFound) || len(tasks.goalIDs) != 0 {
		t.Errorf("error = %v, 呼び出し = %v, want ErrGoalNotFound, なし", err, tasks.goalIDs)
	}
}

func assertReevaluateDirectoryError(t *testing.T) {
	db := openGoalDB(t)
	tx := testdb.Begin(t, db)
	goalID := insertGoalRow(t, tx, insertStudent(t, tx), nil)
	want := errors.New("取得の失敗")

	_, err := newReevaluator(tx, &stubTaskDirectory{err: want}).
		ReevaluateGoalStatus(t.Context(), goalID)

	if !errors.Is(err, want) {
		t.Errorf("error = %v, want %v", err, want)
	}
}
