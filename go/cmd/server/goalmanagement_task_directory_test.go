package main

import (
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

func TestGoalTaskDirectory_FindTaskStatusesByGoalID(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Tasks)
	tx := testdb.Begin(t, db)

	suffix := testdb.Unique(t)
	userID := testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": "dir" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
	goalID := testdb.Insert(t, tx, testdb.Goals, map[string]any{"user_id": userID, "title": "目標"})
	for status := range 3 {
		testdb.Insert(t, tx, testdb.Tasks, map[string]any{
			"user_id": userID, "goal_id": goalID, "title": "タスク", "content": "内容",
			"status": status,
		})
	}
	directory := newGoalTaskDirectory()
	directory.taskContext = taskmanagement.NewContext(tx, nil, nil, nil)

	got, err := directory.FindTaskStatusesByGoalID(t.Context(), goalID, false)
	if err != nil {
		t.Fatalf("FindTaskStatusesByGoalID() error = %v", err)
	}
	slices.Sort(got)

	want := goalmanagement.TaskStatusSet{"completed", "in_progress", "not_started"}
	if !slices.Equal(got, want) {
		t.Errorf("FindTaskStatusesByGoalID() = %v, want %v", got, want)
	}

	closed := testdb.Open(t)
	sqlDB, err := closed.DB()
	if err == nil {
		err = sqlDB.Close()
	}
	if err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}
	failing := newGoalTaskDirectory()
	failing.taskContext = taskmanagement.NewContext(closed, nil, nil, nil)
	if _, err = failing.FindTaskStatusesByGoalID(t.Context(), goalID, false); err == nil {
		t.Error("FindTaskStatusesByGoalID() error = nil, want error")
	}
}
