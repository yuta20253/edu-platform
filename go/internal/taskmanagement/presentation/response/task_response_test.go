package response_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/shared/pagination"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/response"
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

func sampleTask(t *testing.T) application.TaskWithUnits {
	t.Helper()

	dueDate, err := application.NewDueDate("2026-12-27")
	if err != nil {
		t.Fatalf("NewDueDate() error = %v", err)
	}
	// 日本時間では翌日になる時刻
	completedAt := time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC)

	return application.TaskWithUnits{
		Task: &application.Task{
			ID: 1, UserID: 2, GoalID: 3, Title: "件名", Content: "内容", DueDate: dueDate,
			Priority: application.PriorityHigh, Status: application.TaskStatusCompleted,
			CompletedAt: &completedAt,
		},
		// 9 は情報の無い単元
		UnitIDs: application.NewUnitIDSet([]uint{5, 4, 9}),
	}
}

func sampleUnits() []application.UnitRef {
	unit := func(id uint) application.UnitRef {
		return application.UnitRef{
			ID: id, CourseID: 7, UnitName: "単元", CourseLevelNumber: 2,
			CourseLevelName: "標準", CourseSubjectName: "数学",
		}
	}

	return []application.UnitRef{unit(5), unit(4)}
}

func TestNewTaskResponse(t *testing.T) {
	const course = `"course":{"id":7,"level_number":2,"level_name":"標準"}`
	meta := pagination.Meta{CurrentPage: 1, TotalPages: 2, TotalCount: 6, PerPage: 5}

	requireJSON(t, response.NewTaskListResponse(
		[]application.TaskWithUnits{sampleTask(t)}, sampleUnits(), meta),
		`{"tasks":[{"id":1,"user_id":2,"goal_id":3,"title":"件名","content":"内容",`+
			`"due_date":"2026/12/27","priority":"high","status":"completed",`+
			`"completed_at":"2026/12/02","units":[`+
			`{"id":4,"course_id":7,"unit_name":"単元",`+course+`},`+
			`{"id":5,"course_id":7,"unit_name":"単元",`+course+`}]}],`+
			`"meta":{"current_page":1,"total_pages":2,"total_count":6,"per_page":5}}`)

	empty := application.TaskWithUnits{Task: &application.Task{ID: 1, Priority: 3}}
	requireJSON(t, response.NewTaskResponse(empty, nil),
		`{"id":1,"user_id":0,"goal_id":null,"title":"","content":"","due_date":null,`+
			`"priority":"normal","status":"not_started","completed_at":null,"units":[]}`)

	requireJSON(t, response.NewTaskListResponse(nil, nil, pagination.Meta{}),
		`{"tasks":[],"meta":{"current_page":0,"total_pages":0,"total_count":0,"per_page":0}}`)
	requireJSON(t, response.MessageResponse{Message: "完了"}, `{"message":"完了"}`)
}
