package valueobject_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

func TestTaskProgress(t *testing.T) {
	tests := []struct {
		name     string
		progress valueobject.TaskProgress
		value    int
		valid    bool
		want     string
	}{
		{name: "未着手", progress: valueobject.TaskProgressNotStarted,
			value: 0, valid: true, want: "not_started"},
		{name: "進行中", progress: valueobject.TaskProgressInProgress,
			value: 1, valid: true, want: "in_progress"},
		{name: "完了", progress: valueobject.TaskProgressCompleted,
			value: 2, valid: true, want: "completed"},
		{name: "範囲より大きい値", progress: 3, value: 3},
		{name: "負の値", progress: -1, value: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := tt.progress
			if int(p) != tt.value || p.IsValid() != tt.valid || p.String() != tt.want {
				t.Errorf("TaskProgress = (%d, %v, %q), want (%d, %v, %q)",
					int(p), p.IsValid(), p.String(), tt.value, tt.valid, tt.want)
			}
		})
	}
}
