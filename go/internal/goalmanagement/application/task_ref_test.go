package application_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
)

func TestTaskRef_String(t *testing.T) {
	priorities := map[application.TaskRefPriority]string{
		0: "", 1: "very_low", 2: "low", 3: "normal", 4: "high", 5: "very_high", 6: "", -1: "",
	}
	for priority, want := range priorities {
		if got := priority.String(); got != want {
			t.Errorf("TaskRefPriority(%d).String() = %q, want %q", int(priority), got, want)
		}
	}

	statuses := map[application.TaskRefStatus]string{
		0: "not_started", 1: "in_progress", 2: "completed", 3: "", -1: "",
	}
	for status, want := range statuses {
		if got := status.String(); got != want {
			t.Errorf("TaskRefStatus(%d).String() = %q, want %q", int(status), got, want)
		}
	}

	if got := application.TaskRefPriorityVeryLow; got != 1 {
		t.Errorf("TaskRefPriorityVeryLow = %d, want 1", int(got))
	}
	if got := (application.TaskRef{}).TableName(); got != "tasks" {
		t.Errorf("TableName() = %q, want tasks", got)
	}
}
