package application_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
)

func TestDraftTaskStatus_IsValid(t *testing.T) {
	for status, want := range map[application.DraftTaskStatus]bool{
		application.DraftTaskStatusNotStarted: true,
		application.DraftTaskStatusInProgress: true,
		application.DraftTaskStatusCompleted:  true,
		-1:                                    false,
		3:                                     false,
	} {
		if got := status.IsValid(); got != want {
			t.Errorf("DraftTaskStatus(%d).IsValid() = %v, want %v", int(status), got, want)
		}
	}
}

func TestDraftTaskStatus_String(t *testing.T) {
	for status, want := range map[application.DraftTaskStatus]string{
		application.DraftTaskStatusNotStarted: "not_started",
		application.DraftTaskStatusInProgress: "in_progress",
		application.DraftTaskStatusCompleted:  "completed",
	} {
		if got := status.String(); got != want {
			t.Errorf("DraftTaskStatus(%d).String() = %q, want %q", int(status), got, want)
		}
	}
}

func TestDraftTaskStatus_Value(t *testing.T) {
	// draft_tasks.status の整数と同じ値にする
	got := []int{
		int(application.DraftTaskStatusNotStarted),
		int(application.DraftTaskStatusInProgress),
		int(application.DraftTaskStatusCompleted),
	}
	for want, value := range got {
		if value != want {
			t.Errorf("状態の値 = %v, want 0, 1, 2", got)
		}
	}
}
