package application_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
)

func TestGoalStatus_IsValid(t *testing.T) {
	t.Run("宣言済みの値", func(t *testing.T) {
		for _, s := range []application.GoalStatus{
			application.GoalStatusNotStarted,
			application.GoalStatusInProgress,
			application.GoalStatusCompleted,
		} {
			if !s.IsValid() {
				t.Errorf("GoalStatus(%d).IsValid() = false, want true", int(s))
			}
		}
	})

	t.Run("範囲外の値", func(t *testing.T) {
		for _, s := range []application.GoalStatus{-1, 3, 100} {
			if s.IsValid() {
				t.Errorf("GoalStatus(%d).IsValid() = true, want false", int(s))
			}
		}
	})
}

func TestGoalStatus_String(t *testing.T) {
	tests := []struct {
		name   string
		status application.GoalStatus
		value  int
		want   string
	}{
		{name: "未着手", status: application.GoalStatusNotStarted, value: 0, want: "not_started"},
		{name: "進行中", status: application.GoalStatusInProgress, value: 1, want: "in_progress"},
		{name: "完了", status: application.GoalStatusCompleted, value: 2, want: "completed"},
		{name: "範囲外は空文字列", status: application.GoalStatus(3), value: 3, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := int(tt.status); got != tt.value {
				t.Errorf("値 = %d, want %d", got, tt.value)
			}
			if got := tt.status.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseGoalStatus(t *testing.T) {
	t.Run("3つの文字列", func(t *testing.T) {
		for raw, want := range map[string]application.GoalStatus{
			"not_started": application.GoalStatusNotStarted,
			"in_progress": application.GoalStatusInProgress,
			"completed":   application.GoalStatusCompleted,
		} {
			got, err := application.ParseGoalStatus(raw)
			if err != nil || got != want {
				t.Errorf("ParseGoalStatus(%q) = %v, %v, want %v, nil", raw, got, err, want)
			}
		}
	})

	t.Run("未知の文字列", func(t *testing.T) {
		for _, raw := range []string{"", "done", "Completed", " completed", "1"} {
			_, err := application.ParseGoalStatus(raw)
			if !errors.Is(err, application.ErrInvalidGoalStatus) {
				t.Errorf("ParseGoalStatus(%q) error = %v, want ErrInvalidGoalStatus", raw, err)
			}
		}
	})
}
