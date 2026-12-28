package request_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/request"
)

func TestCreateTaskRequest(t *testing.T) {
	for _, raw := range []string{
		`{}`, `{"task":null}`, `{"task":{}}`, `{"task":"x"}`, `{"task":[1]}`,
		`{"task":{"other":1}}`, `{"task":{"title":{}}}`, `{"task":{"title":[1]}}`,
		`{"task":{"unit_ids":"1"}}`, `{"task":{"unit_ids":null}}`,
		`{"task":{"unit_ids":[{}]}}`,
	} {
		if got := decode[request.CreateTaskRequest](t, raw); got.Task != nil {
			t.Errorf("%s: Task = %+v, want nil", raw, got.Task)
		}
	}

	for _, raw := range []string{
		`{"task":{"title":null}}`, `{"task":{"goal_id":1}}`, `{"task":{"unit_ids":[]}}`,
		`{"task":{"memo":null}}`,
	} {
		if got := decode[request.CreateTaskRequest](t, raw); got.Task == nil {
			t.Errorf("%s: Task = nil", raw)
		}
	}

	got := decode[request.CreateTaskRequest](t, `{"task":{"goal_id":"2","title":"件名",`+
		`"content":"内容","priority":3,"due_date":"2026-12-27","memo":"メモ","unit_ids":[1]}}`)
	body := got.Task
	if body == nil || show(body.GoalID.Ptr()) != uint(2) || show(body.Title.Ptr()) != "件名" ||
		show(body.Content.Ptr()) != "内容" || show(body.Priority.Ptr()) != "3" ||
		show(body.DueDate.Ptr()) != "2026-12-27" || body.Memo == nil ||
		show(body.Memo.Ptr()) != "メモ" || len(body.UnitIDs.IDs()) != 1 {
		t.Errorf("Task = %+v", body)
	}
}

func TestUpdateTaskRequest(t *testing.T) {
	for _, raw := range []string{`{}`, `{"task":{}}`, `{"task":{"goal_id":1,"status":2}}`} {
		if got := decode[request.UpdateTaskRequest](t, raw); got.Task != nil {
			t.Errorf("%s: Task = %+v, want nil", raw, got.Task)
		}
	}

	body := decode[request.UpdateTaskRequest](t, `{"task":{"title":"件名"}}`).Task
	if body == nil || show(body.Title.Ptr()) != "件名" || body.UnitIDs != nil ||
		body.Memo != nil {
		t.Errorf("Task = %+v", body)
	}
}
