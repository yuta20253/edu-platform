package application_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
)

func TestNewGoalSummaries(t *testing.T) {
	t.Run("日付の書式と日本時間", assertSummaryDates)
	t.Run("タスクと単元を詰める", assertSummaryUnits)
	t.Run("未設定はnilで一覧は空", assertSummaryEmpty)
}

func summaryOf(t *testing.T, task application.TaskRef) application.TaskSummary {
	t.Helper()

	got := application.NewGoalSummaries([]application.GoalWithTasks{
		{Goal: &application.Goal{ID: 1}, Tasks: []application.TaskRef{task}},
	}, nil)
	if len(got) != 1 || len(got[0].Tasks) != 1 {
		t.Fatalf("NewGoalSummaries() = %+v", got)
	}

	return got[0].Tasks[0]
}

func assertSummaryDates(t *testing.T) {
	dueDate, err := application.NewDueDate("2026-01-05")
	if err != nil {
		t.Fatalf("NewDueDate() error = %v", err)
	}
	due := time.Date(2026, 1, 6, 0, 0, 0, 0, time.UTC)

	got := application.NewGoalSummaries([]application.GoalWithTasks{{
		Goal: &application.Goal{ID: 1, DueDate: dueDate, Status: application.GoalStatusInProgress},
		Tasks: []application.TaskRef{{
			ID: 3, DueDate: &due,
			Priority: application.TaskRefPriorityHigh, Status: application.TaskRefStatusCompleted,
		}},
	}}, nil)

	goal := got[0]
	if goal.Status != "in_progress" || goal.DueDate == nil || *goal.DueDate != "2026/01/05" {
		t.Errorf("goal = %+v", goal)
	}
	task := goal.Tasks[0]
	if task.Priority != "high" || task.Status != "completed" ||
		task.DueDate == nil || *task.DueDate != "2026/01/06" {
		t.Errorf("task = %+v", task)
	}

	// 完了日は日本時間の日付にする
	for _, tt := range []struct {
		utc  time.Time
		want string
	}{
		{utc: time.Date(2026, 12, 31, 14, 59, 59, 0, time.UTC), want: "2026/12/31"},
		{utc: time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC), want: "2027/01/01"},
	} {
		completedAt := summaryOf(t, application.TaskRef{CompletedAt: &tt.utc}).CompletedAt

		if completedAt == nil || *completedAt != tt.want {
			t.Errorf("completed_at(%v) = %v, want %s", tt.utc, completedAt, tt.want)
		}
	}
}

func assertSummaryUnits(t *testing.T) {
	goalID := uint(1)
	description := "説明"
	goals := []application.GoalWithTasks{{
		Goal: &application.Goal{ID: goalID, Title: "目標", Description: &description},
		Tasks: []application.TaskRef{{
			ID: 3, UserID: 2, GoalID: &goalID, Title: "タスク", Content: "内容",
			// 99 は単元の情報が無いため含めない
			UnitIDs: []uint{11, 99, 10},
		}},
	}}
	units := []application.UnitRef{
		{ID: 10, CourseID: 20, UnitName: "方程式", CourseLevelNumber: 2, CourseLevelName: "標準"},
		{ID: 11, CourseID: 20, UnitName: "関数", CourseLevelNumber: 2, CourseLevelName: "標準"},
	}

	got := application.NewGoalSummaries(goals, units)

	course := application.CourseSummary{ID: 20, LevelNumber: 2, LevelName: "標準"}
	want := []application.GoalSummary{{
		ID: 1, Title: "目標", Description: &description, Status: "not_started",
		Tasks: []application.TaskSummary{{
			ID: 3, UserID: 2, GoalID: &goalID, Title: "タスク", Content: "内容",
			Status: "not_started",
			Units: []application.UnitSummary{
				{ID: 11, CourseID: 20, UnitName: "関数", Course: course},
				{ID: 10, CourseID: 20, UnitName: "方程式", Course: course},
			},
		}},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("NewGoalSummaries() = %+v, want %+v", got, want)
	}
}

func assertSummaryEmpty(t *testing.T) {
	if got := application.NewGoalSummaries(nil, nil); got == nil || len(got) != 0 {
		t.Errorf("NewGoalSummaries(nil) = %#v, want 空のスライス", got)
	}

	got := application.NewGoalSummaries(
		[]application.GoalWithTasks{{Goal: &application.Goal{ID: 1}}}, nil)[0]
	if got.Description != nil || got.DueDate != nil || got.Tasks == nil || len(got.Tasks) != 0 {
		t.Errorf("goal = %#v", got)
	}

	task := summaryOf(t, application.TaskRef{ID: 3})
	if task.DueDate != nil || task.CompletedAt != nil || task.Units == nil || len(task.Units) != 0 {
		t.Errorf("task = %#v", task)
	}
}

func TestTaskUnitIDs(t *testing.T) {
	goals := []application.GoalWithTasks{
		{Tasks: []application.TaskRef{{UnitIDs: []uint{3, 1}}, {UnitIDs: []uint{2, 3}}}},
		{Tasks: []application.TaskRef{{UnitIDs: []uint{1}}}},
	}

	if got := application.TaskUnitIDs(goals); !slices.Equal(got, []uint{1, 2, 3}) {
		t.Errorf("TaskUnitIDs() = %v", got)
	}
	// 単元が無くても nil にしない
	if got := application.TaskUnitIDs(nil); got == nil || len(got) != 0 {
		t.Errorf("TaskUnitIDs(nil) = %#v", got)
	}
}
