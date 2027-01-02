package goalmanagement_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// completedTasks は、すべて完了の状態を返す TaskDirectory です。
type completedTasks struct{}

func (completedTasks) FindTaskStatusesByGoalID(
	context.Context, uint, bool,
) (goalmanagement.TaskStatusSet, error) {
	return goalmanagement.TaskStatusSet{"completed"}, nil
}

func newContext(t *testing.T) (*goalmanagement.Context, *gorm.DB, uint) {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Tasks)
	tx := testdb.Begin(t, db)

	return goalmanagement.NewContext(tx, completedTasks{}),
		tx, insertStudent(t, tx)
}

func insertStudent(t *testing.T, tx *gorm.DB) uint {
	t.Helper()

	suffix := testdb.Unique(t)

	return testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": "goalctx" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
}

func insertGoal(t *testing.T, tx *gorm.DB, userID uint, extra map[string]any) uint {
	t.Helper()

	values := map[string]any{"user_id": userID, "title": "目標", "due_date": "2026-12-27"}
	for k, v := range extra {
		values[k] = v
	}

	return testdb.Insert(t, tx, testdb.Goals, values)
}

func TestContext_ReevaluateGoalStatus(t *testing.T) {
	c, tx, userID := newContext(t)
	goalID := insertGoal(t, tx, userID, nil)

	status, err := c.ReevaluateGoalStatus(context.Background(), goalID)
	if err != nil || status.String() != "completed" {
		t.Fatalf("status = %q, err = %v, want completed", status.String(), err)
	}

	var saved int
	err = tx.Raw("SELECT status FROM goals WHERE id = ?", goalID).Scan(&saved).Error
	if err != nil || saved != 2 {
		t.Errorf("保存された status = %d, err = %v, want 2", saved, err)
	}
}

func TestContext_ReevaluateGoalStatusNotFound(t *testing.T) {
	c, tx, userID := newContext(t)
	deleted := insertGoal(t, tx, userID, map[string]any{"deleted_at": time.Now().UTC()})

	_, err := c.ReevaluateGoalStatus(context.Background(), deleted)
	if !errors.Is(err, goalmanagement.ErrGoalNotFound) {
		t.Errorf("err = %v, want ErrGoalNotFound", err)
	}
}

func TestContext_FindGoalsInPeriod(t *testing.T) {
	c, tx, userID := newContext(t)
	first := insertGoal(t, tx, userID, map[string]any{"due_date": "2026-12-01", "status": 1})
	second := insertGoal(t, tx, userID, map[string]any{"due_date": "2026-12-31"})
	insertGoal(t, tx, userID, map[string]any{"due_date": "2027-01-01"})
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }

	got, err := c.FindGoalsInPeriod(context.Background(), userID, day(1), day(31))
	if err != nil {
		t.Fatalf("FindGoalsInPeriod() error = %v", err)
	}

	want := []goalmanagement.GoalSchedule{
		{ID: first, Title: "目標", DueDate: day(1), Status: "in_progress"},
		{ID: second, Title: "目標", DueDate: day(31), Status: "not_started"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("FindGoalsInPeriod() = %+v, want %+v", got, want)
	}

	empty, err := c.FindGoalsInPeriod(context.Background(), insertStudent(t, tx), day(1), day(31))
	if err != nil || empty == nil || len(empty) != 0 {
		t.Errorf("FindGoalsInPeriod() = %#v, err = %v, want 空のスライス", empty, err)
	}
}

func TestContext_FindGoalsByEarliestDueDate(t *testing.T) {
	t.Run("期限と識別子の昇順でlimit件", assertEarliestOrder)
	t.Run("他人と削除済みを含まない", assertEarliestScope)
	t.Run("タスクを含み文字列", assertEarliestTasks)
	t.Run("説明が未設定はnil", assertEarliestNoDescription)
	t.Run("DBの失敗", assertEarliestFailure)
}

func findEarliest(
	t *testing.T, c *goalmanagement.Context, userID uint, limit int,
) []goalmanagement.GoalSummary {
	t.Helper()

	got, err := c.FindGoalsByEarliestDueDate(context.Background(), userID, limit)
	if err != nil {
		t.Fatalf("FindGoalsByEarliestDueDate() error = %v", err)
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

func assertEarliestOrder(t *testing.T) {
	c, tx, userID := newContext(t)
	late := insertGoal(t, tx, userID, map[string]any{"due_date": "2027-03-01"})
	sameFirst := insertGoal(t, tx, userID, map[string]any{"due_date": "2027-02-01"})
	sameSecond := insertGoal(t, tx, userID, map[string]any{"due_date": "2027-02-01"})
	early := insertGoal(t, tx, userID, map[string]any{"due_date": "2027-01-01"})

	got := goalIDs(findEarliest(t, c, userID, 3))
	if want := []uint{early, sameFirst, sameSecond}; !slices.Equal(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}

	got = goalIDs(findEarliest(t, c, userID, 10))
	if want := []uint{early, sameFirst, sameSecond, late}; !slices.Equal(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
}

func assertEarliestScope(t *testing.T) {
	c, tx, userID := newContext(t)
	own := insertGoal(t, tx, userID, nil)
	insertGoal(t, tx, insertStudent(t, tx), nil)
	insertGoal(t, tx, userID, map[string]any{"deleted_at": time.Now().UTC()})

	if got := goalIDs(findEarliest(t, c, userID, 5)); !slices.Equal(got, []uint{own}) {
		t.Errorf("ids = %v, want [%d]", got, own)
	}

	empty := findEarliest(t, c, insertStudent(t, tx), 5)
	if empty == nil || len(empty) != 0 {
		t.Errorf("FindGoalsByEarliestDueDate() = %#v, want 空のスライス", empty)
	}
}

func assertEarliestTasks(t *testing.T) {
	c, tx, userID := newContext(t)
	goalID := insertGoal(t, tx, userID, map[string]any{
		"description": "説明", "status": 1, "due_date": "2027-01-05",
	})
	taskID := testdb.Insert(t, tx, testdb.Tasks, map[string]any{
		"user_id": userID, "goal_id": goalID, "title": "タスク", "content": "内容",
		"priority": 4, "status": 2, "due_date": "2027-01-04",
		"completed_at": time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC),
	})

	got := findEarliest(t, c, userID, 5)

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
		t.Errorf("FindGoalsByEarliestDueDate() = %+v, want %+v", got, want)
	}
}

func assertEarliestNoDescription(t *testing.T) {
	c, tx, userID := newContext(t)
	insertGoal(t, tx, userID, nil)

	got := findEarliest(t, c, userID, 5)

	if len(got) != 1 || got[0].Description != nil {
		t.Errorf("FindGoalsByEarliestDueDate() = %+v, want Description = nil", got)
	}
}

func assertEarliestFailure(t *testing.T) {
	c, _, userID := newContext(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := c.FindGoalsByEarliestDueDate(ctx, userID, 5)

	if got != nil || !errors.Is(err, context.Canceled) {
		t.Errorf("FindGoalsByEarliestDueDate() = %v, %v, want context.Canceled", got, err)
	}
}

func TestContext_FindUserGoal(t *testing.T) {
	t.Run("期限あり", assertFindUserGoal)
	t.Run("見つからない", assertFindUserGoalNotFound)
	t.Run("期限なし", assertFindUserGoalWithoutDueDate)
	t.Run("DBの失敗", assertFindUserGoalFailure)
}

func assertFindUserGoal(t *testing.T) {
	c, tx, userID := newContext(t)
	goalID := insertGoal(t, tx, userID, nil)

	ref, found, err := c.FindUserGoal(context.Background(), goalID, userID)

	if err != nil || !found || ref.ID != goalID || ref.DueDate == nil ||
		ref.DueDate.Format(time.DateOnly) != "2026-12-27" {
		t.Errorf("ref = %+v, found = %v, err = %v", ref, found, err)
	}
}

func assertFindUserGoalNotFound(t *testing.T) {
	c, tx, userID := newContext(t)
	others := insertGoal(t, tx, insertStudent(t, tx), nil)
	deleted := insertGoal(t, tx, userID, map[string]any{"deleted_at": time.Now().UTC()})

	for _, id := range []uint{others, deleted, 0} {
		ref, found, err := c.FindUserGoal(context.Background(), id, userID)
		if err != nil || found || ref != (goalmanagement.GoalRef{}) {
			t.Errorf("%d: ref = %+v, found = %v, err = %v", id, ref, found, err)
		}
	}
}

func assertFindUserGoalWithoutDueDate(t *testing.T) {
	c, tx, userID := newContext(t)
	goalID := insertGoal(t, tx, userID, map[string]any{"due_date": nil})

	ref, found, err := c.FindUserGoal(context.Background(), goalID, userID)

	if err != nil || !found || ref.ID != goalID || ref.DueDate != nil {
		t.Errorf("ref = %+v, found = %v, err = %v", ref, found, err)
	}
}

func assertFindUserGoalFailure(t *testing.T) {
	c, _, userID := newContext(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, found, err := c.FindUserGoal(ctx, 1, userID)
	if found || !errors.Is(err, context.Canceled) {
		t.Errorf("found = %v, err = %v, want context.Canceled", found, err)
	}
	if _, err := c.FindGoalsInPeriod(ctx, userID, time.Now(), time.Now()); err == nil {
		t.Error("FindGoalsInPeriod() error = nil")
	}
}
