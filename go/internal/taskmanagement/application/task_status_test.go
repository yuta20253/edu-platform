package application_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestTaskStatus_String(t *testing.T) {
	tests := []struct {
		name   string
		status application.TaskStatus
		want   string
	}{
		{name: "未着手", status: application.TaskStatusNotStarted, want: "not_started"},
		{name: "進行中", status: application.TaskStatusInProgress, want: "in_progress"},
		{name: "完了", status: application.TaskStatusCompleted, want: "completed"},
		{name: "範囲外は空文字列", status: application.TaskStatus(3), want: ""},
		{name: "負の値は空文字列", status: application.TaskStatus(-1), want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}
