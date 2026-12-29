package contextadapter_test

import (
	"context"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

var _ application.GoalDirectory = (*contextadapter.GoalDirectory)(nil)

func canceled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

func TestGoalDirectory_IsOwnedByUser(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Goals)
	tx := testdb.Begin(t, db)
	student := func() uint {
		suffix := testdb.Unique(t)

		return testdb.Insert(t, tx, testdb.Users, map[string]any{
			"email": "adapter" + suffix + "@example.com", "encrypted_password": "x",
			"jti": "jti-" + suffix,
		})
	}
	owner, other := student(), student()
	goal := testdb.Insert(t, tx, testdb.Goals, map[string]any{"user_id": owner, "title": "目標"})
	deleted := testdb.Insert(t, tx, testdb.Goals, map[string]any{
		"user_id": owner, "title": "削除済み", "deleted_at": time.Now().UTC(),
	})
	// FindUserGoal は TaskDirectory と curriculum を使わない
	directory := contextadapter.NewGoalDirectory(goalmanagement.NewContext(tx, nil, nil))

	for name, tt := range map[string]struct {
		goalID, userID uint
		want           bool
	}{
		"自分の目標":   {goal, owner, true},
		"他の生徒の目標": {goal, other, false},
		"存在しない":   {0, owner, false},
		"削除済み":    {deleted, owner, false},
	} {
		got, err := directory.IsOwnedByUser(t.Context(), tt.goalID, tt.userID)
		if err != nil || got != tt.want {
			t.Errorf("%s: IsOwnedByUser() = %v, %v, want %v", name, got, err, tt.want)
		}
	}

	if _, err := directory.IsOwnedByUser(canceled(), goal, owner); err == nil {
		t.Error("IsOwnedByUser() error = nil, want error")
	}
}
