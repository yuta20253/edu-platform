package taskmanagement_test

import (
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

func TestContext_FindTaskStatusesByGoalID(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Tasks)
	tx := testdb.Begin(t, db)

	suffix := testdb.Unique(t)
	userID := testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": "task" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
	goalID := testdb.Insert(t, tx, testdb.Goals, map[string]any{"user_id": userID, "title": "目標"})
	testdb.Insert(t, tx, testdb.Tasks, map[string]any{
		"user_id": userID, "goal_id": goalID, "title": "タスク", "content": "内容", "status": 1,
	})

	got, err := taskmanagement.NewContext(tx).FindTaskStatusesByGoalID(t.Context(), goalID, false)
	if err != nil {
		t.Fatalf("FindTaskStatusesByGoalID() error = %v", err)
	}
	if want := []string{"in_progress"}; !slices.Equal(got, want) {
		t.Errorf("FindTaskStatusesByGoalID() = %v, want %v", got, want)
	}
}
