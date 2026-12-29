package response_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/response"
)

func requireJSON(t *testing.T, got any, want string) {
	t.Helper()

	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if string(encoded) != want {
		t.Errorf("JSON = %s\nwant %s", encoded, want)
	}
}

func TestNewDraftTaskResponse(t *testing.T) {
	t.Run("全項目", func(t *testing.T) {
		due, err := application.NewDueDate("2026-12-31")
		if err != nil {
			t.Fatalf("NewDueDate() error = %v", err)
		}
		goalID, memo := uint(3), "メモ"
		draftTask := application.DraftTask{
			ID: 1, UserID: 2, GoalID: &goalID, Title: "題", Content: "内容",
			Priority: application.DraftTaskPriorityHigh, DueDate: due,
			Status: application.DraftTaskStatusInProgress, Memo: &memo,
		}
		units := []application.UnitRef{{
			ID: 4, CourseID: 5, UnitName: "方程式", CourseLevelNumber: 6, CourseLevelName: "標準",
		}}

		requireJSON(t, response.NewDraftTaskResponse(draftTask, units),
			`{"id":1,"user_id":2,"goal_id":3,"title":"題","content":"内容","due_date":"2026/12/31",`+
				`"priority":"high","status":"in_progress","completed_at":null,"units":[{"id":4,`+
				`"course_id":5,"unit_name":"方程式",`+
				`"course":{"id":5,"level_number":6,"level_name":"標準"}}]}`)
	})

	t.Run("完了日時", func(t *testing.T) {
		for at, want := range map[time.Time]string{
			time.Date(2026, 12, 31, 14, 59, 59, 0, time.UTC): "2026/12/31",
			time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC):   "2027/01/01",
		} {
			got := response.NewDraftTaskResponse(application.DraftTask{CompletedAt: &at}, nil)
			if got.CompletedAt == nil || *got.CompletedAt != want {
				t.Errorf("completed_at(%v) = %v, want %s", at, got.CompletedAt, want)
			}
		}
		got := response.NewDraftTaskResponse(application.DraftTask{}, nil)
		if got.CompletedAt != nil {
			t.Errorf("未設定の completed_at = %v, want nil", *got.CompletedAt)
		}
	})

	t.Run("単元が無い", func(t *testing.T) {
		draftTask := application.DraftTask{Priority: application.DraftTaskPriorityNormal}
		for _, units := range [][]application.UnitRef{nil, {}} {
			requireJSON(t, response.NewDraftTaskResponse(draftTask, units),
				`{"id":0,"user_id":0,"goal_id":null,"title":"","content":"","due_date":null,`+
					`"priority":"normal","status":"not_started","completed_at":null,"units":[]}`)
		}
	})
}
