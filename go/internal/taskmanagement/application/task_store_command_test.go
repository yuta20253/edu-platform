package application_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

// taskRow は、tasks の行を DB の値のまま読んだものです。
type taskRow struct {
	UserID        uint
	GoalID        *uint
	Title         string
	Content       string
	Priority      int
	DueDate       *string
	EstimatedTime *int
	Status        int
	Memo          *string
	CompletedAt   *time.Time
}

func (e storeEnv) row(id uint) taskRow {
	e.t.Helper()

	var row taskRow
	err := e.tx.Raw("SELECT user_id, goal_id, title, content, priority,"+
		" DATE_FORMAT(due_date, '%Y-%m-%d') AS due_date, estimated_time, status, memo,"+
		" completed_at FROM tasks WHERE id = ?", id).Scan(&row).Error
	if err != nil {
		e.t.Fatalf("タスクの行の取得に失敗しました: %v", err)
	}

	return row
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}

	return *p
}

func (e storeEnv) newTask(dueDate string) *application.Task {
	e.t.Helper()

	return &application.Task{
		UserID: e.userID, GoalID: e.goalID, Title: "新規", Content: "内容",
		Priority: application.PriorityLow, DueDate: newDueDate(e.t, dueDate),
		Status: application.TaskStatusCompleted,
	}
}

func TestTaskStore_Create(t *testing.T) {
	e := newStoreEnv(t)
	task := e.newTask("2026-12-27")

	if err := e.store.Create(t.Context(), task); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	row := e.row(task.ID)
	if row.UserID != e.userID || deref(row.GoalID) != e.goalID || row.Title != "新規" ||
		row.Priority != 2 || deref(row.DueDate) != "2026-12-27" || row.Memo != nil {
		t.Errorf("行 = %+v", row)
	}
	if row.Status != 0 || deref(row.EstimatedTime) != 0 {
		t.Errorf("status = %d, estimated_time = %v, want 0, 0",
			row.Status, deref(row.EstimatedTime))
	}

	t.Run("最も古い日付", func(t *testing.T) {
		old := e.newTask("0001-01-01")
		if err := e.store.Create(t.Context(), old); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		got, err := e.store.FindByID(t.Context(), old.ID)
		if err != nil || got.DueDate.String() != "0001/01/01" {
			t.Errorf("期限日 = %v, %v, want 0001/01/01", got, err)
		}
	})

	t.Run("接続に失敗するとエラー", func(t *testing.T) {
		store := application.NewTaskStore(closedDB(t))
		if err := store.Create(t.Context(), e.newTask("2026-12-27")); err == nil {
			t.Error("Create() error = nil, want error")
		}
		if err := store.Update(t.Context(), &application.Task{ID: 1}); err == nil {
			t.Error("Update() error = nil, want error")
		}
		err := store.UpdateStatus(t.Context(), 1, application.TaskStatusInProgress, nil)
		if err == nil || errors.Is(err, application.ErrTaskNotFound) {
			t.Errorf("UpdateStatus() error = %v, want 接続のエラー", err)
		}
	})
}

func TestTaskStore_Update(t *testing.T) {
	e := newStoreEnv(t)
	completedAt := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	taskID := e.task(e.userID, map[string]any{
		"status": 2, "completed_at": completedAt, "memo": "前", "estimated_time": 30,
	})
	memo := "後"
	task := &application.Task{
		ID: taskID, Title: "変更", Content: "変更後", Priority: application.PriorityVeryHigh,
		DueDate: newDueDate(t, "2027-01-02"), Memo: &memo,
		GoalID: insertGoal(t, e.tx, e.userID), Status: application.TaskStatusNotStarted,
	}

	if err := e.store.Update(t.Context(), task); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	row := e.row(taskID)
	if row.Title != "変更" || row.Content != "変更後" || row.Priority != 5 ||
		deref(row.DueDate) != "2027-01-02" || deref(row.Memo) != "後" {
		t.Errorf("行 = %+v", row)
	}
	if deref(row.GoalID) != e.goalID || row.Status != 2 || row.CompletedAt == nil ||
		!row.CompletedAt.Equal(completedAt) || deref(row.EstimatedTime) != 30 {
		t.Errorf("変えない列 = %+v", row)
	}

	task.Memo = nil
	if err := e.store.Update(t.Context(), task); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got := e.row(taskID).Memo; got != nil {
		t.Errorf("memo = %q, want NULL", *got)
	}
}

func TestTaskStore_UpdateStatus(t *testing.T) {
	e := newStoreEnv(t)
	taskID := e.task(e.userID, map[string]any{"memo": "メモ"})
	before := e.row(taskID)
	now := time.Date(2026, 12, 27, 1, 2, 3, 0, time.UTC)

	for _, completedAt := range []*time.Time{&now, nil} {
		status := application.TaskStatusCompleted
		if completedAt == nil {
			status = application.TaskStatusInProgress
		}
		if err := e.store.UpdateStatus(t.Context(), taskID, status, completedAt); err != nil {
			t.Fatalf("UpdateStatus() error = %v", err)
		}
		row := e.row(taskID)
		if row.Status != int(status) || (row.CompletedAt == nil) != (completedAt == nil) ||
			(completedAt != nil && !row.CompletedAt.Equal(*completedAt)) {
			t.Errorf("status = %d, completed_at = %v", row.Status, row.CompletedAt)
		}
		if row.Title != before.Title || deref(row.Memo) != "メモ" ||
			deref(row.DueDate) != deref(before.DueDate) {
			t.Errorf("変えない列 = %+v", row)
		}
	}
}
