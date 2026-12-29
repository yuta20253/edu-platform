package application_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
)

func TestDraftTaskPriority_IsValid(t *testing.T) {
	for priority, want := range map[application.DraftTaskPriority]bool{
		0:                                     false,
		application.DraftTaskPriorityVeryLow:  true,
		application.DraftTaskPriorityLow:      true,
		application.DraftTaskPriorityNormal:   true,
		application.DraftTaskPriorityHigh:     true,
		application.DraftTaskPriorityVeryHigh: true,
		6:                                     false,
	} {
		if got := priority.IsValid(); got != want {
			t.Errorf("DraftTaskPriority(%d).IsValid() = %v, want %v", int(priority), got, want)
		}
	}
}

func TestDraftTaskPriority_String(t *testing.T) {
	for priority, want := range map[application.DraftTaskPriority]string{
		application.DraftTaskPriorityVeryLow:  "very_low",
		application.DraftTaskPriorityLow:      "low",
		application.DraftTaskPriorityNormal:   "normal",
		application.DraftTaskPriorityHigh:     "high",
		application.DraftTaskPriorityVeryHigh: "very_high",
	} {
		if got := priority.String(); got != want {
			t.Errorf("DraftTaskPriority(%d).String() = %q, want %q", int(priority), got, want)
		}
	}
}

func TestDraftTaskPriority_Value(t *testing.T) {
	// draft_tasks.priority の整数と同じく、1から始まる
	if application.DraftTaskPriorityVeryLow != 1 || application.DraftTaskPriorityVeryHigh != 5 {
		t.Errorf("優先度の値 = %d〜%d, want 1〜5",
			int(application.DraftTaskPriorityVeryLow), int(application.DraftTaskPriorityVeryHigh))
	}
}
