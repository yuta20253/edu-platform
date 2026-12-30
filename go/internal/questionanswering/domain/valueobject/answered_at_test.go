package valueobject_test

import (
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

func TestNewAnsweredAt(t *testing.T) {
	t.Run("指定した日時を持つ", func(t *testing.T) {
		at := time.Date(2026, 12, 30, 1, 2, 3, 0, time.UTC)

		got, err := valueobject.NewAnsweredAt(at)
		if err != nil || !got.Value().Equal(at) {
			t.Errorf("NewAnsweredAt() = %v, %v, want %v", got.Value(), err, at)
		}
	})

	t.Run("ゼロ値を拒否する", func(t *testing.T) {
		if _, err := valueobject.NewAnsweredAt(time.Time{}); err == nil {
			t.Error("NewAnsweredAt() error = nil, want error")
		}
	})
}
