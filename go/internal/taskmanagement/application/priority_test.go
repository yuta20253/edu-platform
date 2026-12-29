package application_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestPriority_IsValid(t *testing.T) {
	for p := application.Priority(0); p <= 6; p++ {
		if got, want := p.IsValid(), p >= 1 && p <= 5; got != want {
			t.Errorf("Priority(%d).IsValid() = %v, want %v", p, got, want)
		}
	}
}

func TestPriority_String(t *testing.T) {
	tests := map[application.Priority]string{
		application.PriorityVeryLow:  "very_low",
		application.PriorityLow:      "low",
		application.PriorityNormal:   "normal",
		application.PriorityHigh:     "high",
		application.PriorityVeryHigh: "very_high",
		0:                            "",
		6:                            "",
	}

	for p, want := range tests {
		if got := p.String(); got != want {
			t.Errorf("Priority(%d).String() = %q, want %q", p, got, want)
		}
	}
}

func TestParsePriority(t *testing.T) {
	assert := func(t *testing.T, raw string, want application.Priority, wantErr error) {
		t.Helper()

		got, err := application.ParsePriority(raw)
		if got != want || !errors.Is(err, wantErr) {
			t.Errorf("ParsePriority(%q) = %v, %v, want %v, %v", raw, got, err, want, wantErr)
		}
	}

	t.Run("優先度名", func(t *testing.T) {
		for raw, want := range map[string]application.Priority{
			"very_low": 1, "low": 2, "normal": 3, "high": 4, "very_high": 5,
		} {
			assert(t, raw, want, nil)
		}
	})

	t.Run("数値の文字列", func(t *testing.T) {
		for raw, want := range map[string]application.Priority{
			"1": 1, "2": 2, "3": 3, "4": 4, "5": 5, "03": 3,
		} {
			assert(t, raw, want, nil)
		}
	})

	t.Run("定義外の数値", func(t *testing.T) {
		for _, raw := range []string{"0", "6", "9", "99999999999999999999", "-1", "+3", "3.0"} {
			assert(t, raw, 0, application.ErrPriorityRequired)
		}
	})

	t.Run("定義外の優先度名", func(t *testing.T) {
		for _, raw := range []string{"urgent", "Normal", " 3", ""} {
			assert(t, raw, 0, application.ErrPriorityRequired)
		}
	})
}
