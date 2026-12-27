package response_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/pagination"
)

func requireJSON(t *testing.T, v any, want string) {
	t.Helper()

	got, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if string(got) != want {
		t.Errorf("JSON = %s\nwant %s", got, want)
	}
}

func goalWithTasks(t *testing.T, tasks ...application.TaskRef) application.GoalWithTasks {
	t.Helper()

	dueDate, err := application.NewDueDate("2026-12-27")
	if err != nil {
		t.Fatalf("NewDueDate() error = %v", err)
	}
	description := "説明"

	return application.GoalWithTasks{
		Goal: &application.Goal{
			ID: 1, UserID: 2, Title: "目標", Description: &description, DueDate: dueDate,
			Status: application.GoalStatusInProgress,
		},
		Tasks: tasks,
	}
}

func TestNewGoalResponse(t *testing.T) {
	t.Run("すべての項目", func(t *testing.T) {
		goalID := uint(1)
		due := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
		done := time.Date(2026, 1, 4, 3, 0, 0, 0, time.UTC)
		task := application.TaskRef{
			ID: 3, UserID: 2, GoalID: &goalID, Title: "タスク", Content: "内容",
			Priority: application.TaskRefPriorityHigh, Status: application.TaskRefStatusCompleted,
			DueDate: &due, CompletedAt: &done,
		}

		requireJSON(t, response.NewGoalResponse(goalWithTasks(t, task), nil),
			`{"id":1,"title":"目標","description":"説明","status":"in_progress",`+
				`"due_date":"2026/12/27","tasks":[{"id":3,"user_id":2,"goal_id":1,"title":"タスク",`+
				`"content":"内容","due_date":"2026/01/05","priority":"high","status":"completed",`+
				`"completed_at":"2026/01/04","units":[]}]}`)
	})

	t.Run("未設定の項目はnullで空の一覧は配列", func(t *testing.T) {
		goal := application.GoalWithTasks{Goal: &application.Goal{ID: 1, Title: "目標"}}

		requireJSON(t, response.NewGoalResponse(goal, nil),
			`{"id":1,"title":"目標","description":null,"status":"not_started",`+
				`"due_date":null,"tasks":[]}`)
	})

	t.Run("completed_atは日本時間の日付", func(t *testing.T) {
		for _, tt := range []struct {
			utc  time.Time
			want string
		}{
			{utc: time.Date(2026, 12, 31, 14, 59, 59, 0, time.UTC), want: "2026/12/31"},
			{utc: time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC), want: "2027/01/01"},
		} {
			task := application.TaskRef{ID: 3, CompletedAt: &tt.utc}

			got := response.NewGoalResponse(goalWithTasks(t, task), nil).Tasks[0].CompletedAt

			if got == nil || *got != tt.want {
				t.Errorf("completed_at(%v) = %v, want %s", tt.utc, got, tt.want)
			}
		}
	})

	t.Run("単元を詰める", func(t *testing.T) {
		units := []application.UnitRef{
			{ID: 10, CourseID: 20, UnitName: "方程式", CourseLevelNumber: 2, CourseLevelName: "標準"},
			{ID: 11, CourseID: 20, UnitName: "関数", CourseLevelNumber: 2, CourseLevelName: "標準"},
		}
		// 99 は単元の情報が無いため含めない
		task := application.TaskRef{ID: 3, UnitIDs: []uint{11, 99, 10}}

		got := response.NewGoalResponse(goalWithTasks(t, task), units).Tasks[0].Units

		requireJSON(t, got,
			`[{"id":11,"course_id":20,"unit_name":"関数",`+
				`"course":{"id":20,"level_number":2,"level_name":"標準"}},`+
				`{"id":10,"course_id":20,"unit_name":"方程式",`+
				`"course":{"id":20,"level_number":2,"level_name":"標準"}}]`)
	})
}

func TestNewGoalListResponse(t *testing.T) {
	meta := pagination.Meta{CurrentPage: 1, TotalPages: 0, TotalCount: 0, PerPage: 5}

	requireJSON(t, response.NewGoalListResponse(nil, nil, meta),
		`{"goals":[],"meta":{"current_page":1,"total_pages":0,"total_count":0,"per_page":5}}`)

	got := response.NewGoalListResponse(
		[]application.GoalWithTasks{goalWithTasks(t)}, nil, meta)
	if len(got.Goals) != 1 || got.Goals[0].ID != 1 {
		t.Errorf("Goals = %+v", got.Goals)
	}
}
