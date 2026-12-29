package valueobject_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

func TestNewTimeSpentSec(t *testing.T) {
	tests := []struct {
		name string
		raw  *int
	}{
		{name: "未指定を許容する", raw: nil},
		{name: "0秒", raw: new(0)},
		{name: "3600秒", raw: new(3600)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := valueobject.NewTimeSpentSec(tt.raw)
			if err != nil {
				t.Fatalf("NewTimeSpentSec() error = %v", err)
			}
			if got.IsZero() != (tt.raw == nil) {
				t.Errorf("IsZero() = %v", got.IsZero())
			}
			if v := got.Value(); tt.raw == nil && v != nil ||
				tt.raw != nil && (v == nil || *v != *tt.raw) {
				t.Errorf("Value() = %v, want %v", v, tt.raw)
			}
		})
	}

	t.Run("元の値や取り出した値を書き換えても変わらない", func(t *testing.T) {
		raw := 10
		got, err := valueobject.NewTimeSpentSec(&raw)
		if err != nil {
			t.Fatalf("NewTimeSpentSec() error = %v", err)
		}
		raw = 20
		*got.Value() = 30
		if v := got.Value(); *v != 10 {
			t.Errorf("Value() = %d, want 10", *v)
		}
	})
}

func TestNewTimeSpentSec_範囲外(t *testing.T) {
	tests := []struct {
		name    string
		raw     int
		message string
	}{
		{name: "-1秒", raw: -1, message: "解答時間は0以上の値にしてください"},
		{name: "3601秒", raw: 3601, message: "解答時間は3600以下の値にしてください"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := valueobject.NewTimeSpentSec(&tt.raw)
			if !errors.Is(err, domain.ErrInvalidTimeSpentSec) {
				t.Fatalf("error = %v, want ErrInvalidTimeSpentSec", err)
			}
			if err.Error() != tt.message {
				t.Errorf("message = %q, want %q", err.Error(), tt.message)
			}
		})
	}
}
