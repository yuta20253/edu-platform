package application_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

// fakeReevaluator は、呼び出された目標の識別子を記録する GoalStatusReevaluator です。
type fakeReevaluator struct {
	goalIDs []uint
	err     error
}

func (f *fakeReevaluator) ReevaluateGoalStatus(_ context.Context, goalID uint) error {
	f.goalIDs = append(f.goalIDs, goalID)

	return f.err
}

func newService(db *gorm.DB, reevaluator application.GoalStatusReevaluator) *application.Service {
	return application.NewService(gormtx.NewTransactionManager(db),
		application.NewTaskStore(db), application.NewTaskUnitLinkStore(db), reevaluator)
}

func TestService_StartTask(t *testing.T) {
	t.Run("未着手", assertStartTaskStarts)
	t.Run("進行中と完了", assertStartTaskDoesNothing)
	t.Run("呼び出し側のトランザクション", assertStartTaskJoinsTransaction)
	t.Run("再評価に失敗したら戻す", assertStartTaskRollsBack)
	t.Run("失敗を返す", assertStartTaskFails)
}

func assertStartTaskStarts(t *testing.T) {
	e := newStoreEnv(t)
	taskID := e.task(e.userID, nil)
	reevaluator := &fakeReevaluator{}

	got, err := newService(e.tx, reevaluator).StartTask(t.Context(), taskID)
	if err != nil || got != application.TaskStatusInProgress {
		t.Fatalf("StartTask() = %v, %v, want in_progress", got, err)
	}
	if row := e.row(taskID); row.Status != 1 || row.CompletedAt != nil {
		t.Errorf("status = %d, completed_at = %v", row.Status, row.CompletedAt)
	}
	if !slices.Equal(reevaluator.goalIDs, []uint{e.goalID}) {
		t.Errorf("再評価した目標 = %v, want [%d]", reevaluator.goalIDs, e.goalID)
	}
}

func assertStartTaskDoesNothing(t *testing.T) {
	e := newStoreEnv(t)
	for _, status := range []application.TaskStatus{
		application.TaskStatusInProgress, application.TaskStatusCompleted,
	} {
		taskID := e.task(e.userID, map[string]any{"status": int(status)})
		reevaluator := &fakeReevaluator{}
		before := e.updatedAt(taskID)

		got, err := newService(e.tx, reevaluator).StartTask(t.Context(), taskID)
		if err != nil || got != status {
			t.Errorf("StartTask() = %v, %v, want %v", got, err, status)
		}
		if e.row(taskID).Status != int(status) || !e.updatedAt(taskID).Equal(before) {
			t.Errorf("%v のタスクが更新されています", status)
		}
		if len(reevaluator.goalIDs) != 0 {
			t.Errorf("再評価が呼ばれています: %v", reevaluator.goalIDs)
		}
	}
}

func assertStartTaskJoinsTransaction(t *testing.T) {
	db := openTaskDB(t)
	_, taskID := committedTask(t, db)
	rollback := errors.New("取り消し")

	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, _ *gorm.DB) error {
		if _, err := newService(db, &fakeReevaluator{}).StartTask(ctx, taskID); err != nil {
			return err
		}

		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("RunInTx() error = %v", err)
	}

	task, err := application.NewTaskStore(db).FindByID(t.Context(), taskID)
	if err != nil || task.Status != application.TaskStatusNotStarted {
		t.Errorf("FindByID() = %+v, %v, want 未着手のまま", task, err)
	}
}

func assertStartTaskRollsBack(t *testing.T) {
	db := openTaskDB(t)
	_, taskID := committedTask(t, db)
	failure := errors.New("再評価の失敗")

	_, err := newService(db, &fakeReevaluator{err: failure}).StartTask(t.Context(), taskID)
	if !errors.Is(err, failure) {
		t.Fatalf("StartTask() error = %v, want %v", err, failure)
	}

	task, err := application.NewTaskStore(db).FindByID(t.Context(), taskID)
	if err != nil || task.Status != application.TaskStatusNotStarted {
		t.Errorf("FindByID() = %+v, %v, want 未着手のまま", task, err)
	}
}

func assertStartTaskFails(t *testing.T) {
	e := newStoreEnv(t)
	taskID := e.task(e.userID, nil)
	failure := errors.New("再評価の失敗")

	_, err := newService(e.tx, &fakeReevaluator{err: failure}).StartTask(t.Context(), taskID)
	if !errors.Is(err, failure) {
		t.Errorf("StartTask() error = %v, want %v", err, failure)
	}
	_, err = newService(e.tx, &fakeReevaluator{}).StartTask(t.Context(), 0)
	if !errors.Is(err, application.ErrTaskNotFound) {
		t.Errorf("StartTask() error = %v, want %v", err, application.ErrTaskNotFound)
	}

	// 読み取りはできて、書き込みが失敗する
	writeFailure := errors.New("書き込みの失敗")
	other := e.task(e.userID, nil)
	db := e.tx.Session(&gorm.Session{NewDB: true})
	err = db.Callback().Update().Before("gorm:update").Register("fail_update",
		func(tx *gorm.DB) { _ = tx.AddError(writeFailure) })
	if err != nil {
		t.Fatalf("コールバックの登録に失敗しました: %v", err)
	}
	_, err = newService(db, &fakeReevaluator{}).StartTask(t.Context(), other)
	if !errors.Is(err, writeFailure) {
		t.Errorf("StartTask() error = %v, want %v", err, writeFailure)
	}
}

func (e storeEnv) updatedAt(id uint) (updatedAt time.Time) {
	e.t.Helper()

	err := e.tx.Raw("SELECT updated_at FROM tasks WHERE id = ?", id).Scan(&updatedAt).Error
	if err != nil {
		e.t.Fatalf("updated_at の取得に失敗しました: %v", err)
	}

	return updatedAt
}

// insertLinkedTask は、単元を1件紐づけたタスクと、その単元の識別子を返します。
func (e storeEnv) insertLinkedTask(values map[string]any) (taskID, unitID uint) {
	e.t.Helper()

	taskID = e.task(e.userID, values)
	unitID = insertUnit(e.t, e.tx)
	testdb.Insert(e.t, e.tx, testdb.TaskUnits,
		map[string]any{"task_id": taskID, "unit_id": unitID})

	return taskID, unitID
}
