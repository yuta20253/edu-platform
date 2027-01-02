package goalmanagement_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestContext_FindUpcomingGoals(t *testing.T) {
	t.Run("期限と識別子の昇順でlimit件", assertUpcomingOrder)
	t.Run("他人と削除済みを含まない", assertUpcomingScope)
	t.Run("タスクを含み文字列", assertUpcomingTasks)
	t.Run("説明が未設定はnil", assertUpcomingNoDescription)
	t.Run("DBの失敗", assertUpcomingFailure)
}

func findUpcoming(
	t *testing.T, c *goalmanagement.Context, userID uint, limit int,
) []goalmanagement.GoalSummary {
	t.Helper()

	got, err := c.FindUpcomingGoals(context.Background(), userID, limit)
	if err != nil {
		t.Fatalf("FindUpcomingGoals() error = %v", err)
	}

	return got
}

func goalIDs(goals []goalmanagement.GoalSummary) []uint {
	ids := make([]uint, 0, len(goals))
	for _, g := range goals {
		ids = append(ids, g.ID)
	}

	return ids
}

func assertUpcomingOrder(t *testing.T) {
	c, tx, userID := newContext(t)
	late := insertGoal(t, tx, userID, map[string]any{"due_date": "2027-03-01"})
	sameFirst := insertGoal(t, tx, userID, map[string]any{"due_date": "2027-02-01"})
	sameSecond := insertGoal(t, tx, userID, map[string]any{"due_date": "2027-02-01"})
	early := insertGoal(t, tx, userID, map[string]any{"due_date": "2027-01-01"})

	got := goalIDs(findUpcoming(t, c, userID, 3))
	if want := []uint{early, sameFirst, sameSecond}; !slices.Equal(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}

	got = goalIDs(findUpcoming(t, c, userID, 10))
	if want := []uint{early, sameFirst, sameSecond, late}; !slices.Equal(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
}

func assertUpcomingScope(t *testing.T) {
	c, tx, userID := newContext(t)
	own := insertGoal(t, tx, userID, nil)
	insertGoal(t, tx, insertStudent(t, tx), nil)
	insertGoal(t, tx, userID, map[string]any{"deleted_at": time.Now().UTC()})

	if got := goalIDs(findUpcoming(t, c, userID, 5)); !slices.Equal(got, []uint{own}) {
		t.Errorf("ids = %v, want [%d]", got, own)
	}

	empty := findUpcoming(t, c, insertStudent(t, tx), 5)
	if empty == nil || len(empty) != 0 {
		t.Errorf("FindUpcomingGoals() = %#v, want 空のスライス", empty)
	}
}

func assertUpcomingTasks(t *testing.T) {
	c, tx, userID := newContext(t)
	goalID := insertGoal(t, tx, userID, map[string]any{
		"description": "説明", "status": 1, "due_date": "2027-01-05",
	})
	taskID := testdb.Insert(t, tx, testdb.Tasks, map[string]any{
		"user_id": userID, "goal_id": goalID, "title": "タスク", "content": "内容",
		"priority": 4, "status": 2, "due_date": "2027-01-04",
		"completed_at": time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC),
	})

	got := findUpcoming(t, c, userID, 5)

	text := func(s string) *string { return &s }
	want := []goalmanagement.GoalSummary{{
		ID: goalID, Title: "目標", Description: text("説明"), Status: "in_progress",
		DueDate: text("2027/01/05"),
		Tasks: []goalmanagement.TaskSummary{{
			ID: taskID, UserID: userID, GoalID: &goalID, Title: "タスク", Content: "内容",
			DueDate: text("2027/01/04"), Priority: "high", Status: "completed",
			CompletedAt: text("2027/01/03"),
		}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FindUpcomingGoals() = %+v, want %+v", got, want)
	}
}

func assertUpcomingNoDescription(t *testing.T) {
	c, tx, userID := newContext(t)
	insertGoal(t, tx, userID, nil)

	got := findUpcoming(t, c, userID, 5)

	if len(got) != 1 || got[0].Description != nil {
		t.Errorf("FindUpcomingGoals() = %+v, want Description = nil", got)
	}
}

func assertUpcomingFailure(t *testing.T) {
	c, _, userID := newContext(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := c.FindUpcomingGoals(ctx, userID, 5)

	if got != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("FindUpcomingGoals() = %v, %v, want context.Canceled", got, err)
	}
}
