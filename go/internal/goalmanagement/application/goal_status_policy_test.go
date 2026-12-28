package application_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
)

func TestGoalStatusPolicy_Decide(t *testing.T) {
	tests := []struct {
		name     string
		statuses application.TaskStatusSet
		want     application.GoalStatus
	}{
		{name: "タスクが0件", statuses: application.TaskStatusSet{}, want: application.GoalStatusNotStarted},
		{name: "すべて完了", statuses: application.TaskStatusSet{"completed", "completed"},
			want: application.GoalStatusCompleted},
		{name: "進行中がある", statuses: application.TaskStatusSet{"not_started", "in_progress"},
			want: application.GoalStatusInProgress},
		{name: "完了と未着手が混在", statuses: application.TaskStatusSet{"completed", "not_started"},
			want: application.GoalStatusInProgress},
		{name: "すべて未着手", statuses: application.TaskStatusSet{"not_started", "not_started"},
			want: application.GoalStatusNotStarted},
	}

	policy := application.NewGoalStatusPolicy()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := policy.Decide(tt.statuses); got != tt.want {
				t.Errorf("Decide(%v) = %v, want %v", tt.statuses, got, tt.want)
			}
		})
	}
}
