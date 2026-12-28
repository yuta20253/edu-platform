package application_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestTaskUnitLink_TableName(t *testing.T) {
	if got := (application.TaskUnitLink{}).TableName(); got != "task_units" {
		t.Errorf("TableName() = %q, want task_units", got)
	}
}
