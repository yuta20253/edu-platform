package contextadapter_test

import (
	"context"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/infrastructure/contextadapter"
)

var _ application.GoalDirectory = (*contextadapter.GoalDirectory)(nil)

// completedTasks は、すべて完了の状態を返す TaskDirectory です。
type completedTasks struct{}

func (completedTasks) FindTaskStatusesByGoalID(
	context.Context, uint, bool,
) (goalmanagement.TaskStatusSet, error) {
	return goalmanagement.TaskStatusSet{"completed"}, nil
}

type env struct {
	goals         *goalmanagement.Context
	tx            *gorm.DB
	userID, other uint
}

func newEnv(t *testing.T) env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Tasks)
	tx := testdb.Begin(t, db)
	student := func() uint {
		suffix := testdb.Unique(t)

		return testdb.Insert(t, tx, testdb.Users, map[string]any{
			"email": "adapter" + suffix + "@example.com", "encrypted_password": "x",
			"jti": "jti-" + suffix,
		})
	}

	return env{
		goals: goalmanagement.NewContext(tx, completedTasks{}, nil),
		tx:    tx, userID: student(), other: student(),
	}
}

func (e env) goal(t *testing.T, dueDate any) uint {
	t.Helper()

	return testdb.Insert(t, e.tx, testdb.Goals, map[string]any{
		"user_id": e.userID, "title": "目標", "due_date": dueDate,
	})
}

func canceled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

func TestGoalDirectory_IsOwnedByUser(t *testing.T) {
	e := newEnv(t)
	directory := contextadapter.NewGoalDirectory(e.goals)
	goalID := e.goal(t, nil)

	for name, tt := range map[string]struct {
		goalID, userID uint
		want           bool
	}{
		"自分の目標": {goalID, e.userID, true},
		"他人の目標": {goalID, e.other, false},
		"存在しない": {0, e.userID, false},
	} {
		got, err := directory.IsOwnedByUser(t.Context(), tt.goalID, tt.userID)
		if err != nil || got != tt.want {
			t.Errorf("%s: IsOwnedByUser() = %v, %v, want %v", name, got, err, tt.want)
		}
	}

	if _, err := directory.IsOwnedByUser(canceled(), goalID, e.userID); err == nil {
		t.Error("IsOwnedByUser() error = nil, want error")
	}
}

func TestGoalDirectory_FindDueDate(t *testing.T) {
	e := newEnv(t)
	directory := contextadapter.NewGoalDirectory(e.goals)
	dated, undated := e.goal(t, "2026-12-27"), e.goal(t, nil)

	due, found, err := directory.FindDueDate(t.Context(), dated, e.userID)
	if err != nil || !found || due == nil || due.Format(time.DateOnly) != "2026-12-27" {
		t.Errorf("期限あり: %v, %v, %v", due, found, err)
	}
	due, found, err = directory.FindDueDate(t.Context(), undated, e.userID)
	if err != nil || !found || due != nil {
		t.Errorf("期限なし: %v, %v, %v", due, found, err)
	}
	due, found, err = directory.FindDueDate(t.Context(), dated, e.other)
	if err != nil || found || due != nil {
		t.Errorf("他人の目標: %v, %v, %v", due, found, err)
	}
	if _, _, err = directory.FindDueDate(canceled(), dated, e.userID); err == nil {
		t.Error("FindDueDate() error = nil, want error")
	}
}
