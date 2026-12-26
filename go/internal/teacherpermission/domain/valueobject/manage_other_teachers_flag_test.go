package valueobject_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

func TestNewManageOtherTeachersFlag(t *testing.T) {
	t.Run("真偽値を保持する", func(t *testing.T) {
		for _, raw := range []bool{true, false} {
			if got := valueobject.NewManageOtherTeachersFlag(raw).CanManage(); got != raw {
				t.Errorf("CanManage() = %v, want %v", got, raw)
			}
		}
	})
}
