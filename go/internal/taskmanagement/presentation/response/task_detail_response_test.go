package response_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/response"
)

func TestNewTaskDetailResponse(t *testing.T) {
	const course = `"course":{"id":7,"level_number":2,"level_name":"標準",` +
		`"subject_name":"数学"}`

	requireJSON(t, response.NewTaskDetailResponse(
		sampleTask(t), sampleUnits(), application.NewUnitIDSet([]uint{5})),
		`{"id":1,"user_id":2,"goal_id":3,"title":"件名","content":"内容",`+
			`"due_date":"2026/12/27","priority":"high","status":"completed",`+
			`"completed_at":"2026/12/02","units":[`+
			`{"id":4,"course_id":7,"unit_name":"単元",`+course+`,"started":false},`+
			`{"id":5,"course_id":7,"unit_name":"単元",`+course+`,"started":true}]}`)
}
