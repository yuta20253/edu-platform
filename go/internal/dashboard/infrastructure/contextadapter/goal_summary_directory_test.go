package contextadapter_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/dashboard/application"
	"github.com/yuta20253/edu-platform/go/internal/dashboard/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestGoalSummaryDirectory(t *testing.T) {
	t.Run("変換する", assertConvertGoals)
	t.Run("失敗はラップする", assertGoalsError)
}

// newGoalDirectory は、目標を持たない生徒と、テスト用のトランザクションを使う参照を返します。
func newGoalDirectory(
	t *testing.T,
) (application.GoalSummaryDirectory, *gorm.DB, uint) {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.TaskUnits)
	tx := testdb.Begin(t, db)
	suffix := testdb.Unique(t)
	userID := testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": "dashgoal" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
	goals := goalmanagement.NewContext(tx, nil, curriculum.NewContext(tx, nil))

	return contextadapter.NewGoalSummaryDirectory(goals), tx, userID
}

func assertConvertGoals(t *testing.T) {
	directory, tx, userID := newGoalDirectory(t)
	goalID := testdb.Insert(t, tx, testdb.Goals, map[string]any{
		"user_id": userID, "title": "目標", "description": "説明",
		"status": 1, "due_date": "2027-01-05",
	})
	bare := testdb.Insert(t, tx, testdb.Goals,
		map[string]any{"user_id": userID, "title": "後の目標", "due_date": "2027-02-01"})
	subject := testdb.Insert(t, tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	courseID := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_number": 2, "level_name": "標準"})
	unitID := testdb.Insert(t, tx, testdb.Units,
		map[string]any{"course_id": courseID, "unit_name": "単元"})
	taskID := testdb.Insert(t, tx, testdb.Tasks, map[string]any{
		"user_id": userID, "goal_id": goalID, "title": "タスク", "content": "内容",
		"priority": 4, "status": 2, "due_date": "2027-01-04",
		"completed_at": time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC),
	})
	testdb.Insert(t, tx, testdb.TaskUnits,
		map[string]any{"task_id": taskID, "unit_id": unitID})

	got, err := directory.FindUpcomingGoals(context.Background(), userID, 5)
	if err != nil {
		t.Fatalf("FindUpcomingGoals() error = %v", err)
	}

	text := func(s string) *string { return &s }
	want := []application.GoalSummary{{
		ID: goalID, Title: "目標", Description: text("説明"), Status: "in_progress",
		DueDate: text("2027/01/05"),
		Tasks: []application.TaskSummary{{
			ID: taskID, UserID: userID, GoalID: &goalID, Title: "タスク", Content: "内容",
			DueDate: text("2027/01/04"), Priority: "high", Status: "completed",
			CompletedAt: text("2027/01/03"),
			Units: []application.UnitSummary{{
				ID: unitID, CourseID: courseID, UnitName: "単元",
				Course: application.CourseSummary{ID: courseID, LevelNumber: 2, LevelName: "標準"},
			}},
		}},
	}, {
		ID: bare, Title: "後の目標", Status: "not_started", DueDate: text("2027/02/01"),
		Tasks: []application.TaskSummary{},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("FindUpcomingGoals() = %+v, want %+v", got, want)
	}
}

func assertGoalsError(t *testing.T) {
	directory, _, userID := newGoalDirectory(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := directory.FindUpcomingGoals(ctx, userID, 5)

	if got != nil || !errors.Is(err, context.Canceled) || err == context.Canceled {
		t.Errorf("FindUpcomingGoals() = %v, %v, want context.Canceled をラップしたエラー", got, err)
	}
}
