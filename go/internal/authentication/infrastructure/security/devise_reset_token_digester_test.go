package security_test

import (
	"strings"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
)

var _ service.ResetTokenDigester = (*security.DeviseResetTokenDigester)(nil)

func newDigester(t *testing.T, secretKeyBase string) *security.DeviseResetTokenDigester {
	t.Helper()

	digester, err := security.NewDeviseResetTokenDigester(secretKeyBase)
	if err != nil {
		t.Fatalf("NewDeviseResetTokenDigester() error = %v", err)
	}

	return digester
}

func TestDeviseResetTokenDigester(t *testing.T) {
	secret := strings.Repeat("a", 128)

	t.Run("Railsと同じ値", func(t *testing.T) {
		const want = "7398fd58f64cbed90cac84d812b1e4559d9b223b9175d60796ba1830f8f38ce6"

		if got := newDigester(t, secret).Digest("sampletoken123"); got != want {
			t.Errorf("Digest() = %s, want %s", got, want)
		}
	})

	t.Run("同じ入力で同じダイジェスト", func(t *testing.T) {
		first := newDigester(t, secret).Digest("token")

		if second := newDigester(t, secret).Digest("token"); first != second {
			t.Errorf("Digest() = %s と %s, want 同じ値", first, second)
		}
	})

	t.Run("入力が異なれば別のダイジェスト", func(t *testing.T) {
		digester := newDigester(t, secret)

		if digester.Digest("token-1") == digester.Digest("token-2") {
			t.Error("Digest() が別のトークンで同じ値です")
		}
	})

	t.Run("生成", func(t *testing.T) {
		digester, err := security.NewDeviseResetTokenDigester(secret)
		if err != nil || digester == nil {
			t.Errorf("NewDeviseResetTokenDigester() = %v, %v, want 生成できる", digester, err)
		}
	})
}
