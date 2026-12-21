package security_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
)

var _ service.ResetTokenDigester = (*security.DeviseResetTokenDigester)(nil)

// fipsOnlyChildEnv は、鍵の導出が失敗する条件で動かす子プロセスであることを示します。
const fipsOnlyChildEnv = "DIGESTER_FIPS_ONLY_CHILD"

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

	t.Run("生成", testNewDigesterKeyDerivationError)
}

// testNewDigesterKeyDerivationError は、鍵の導出の失敗がエラーになることを確かめます。
// FIPS 140 専用モードは短い鍵の導出を拒否するため、そのモードを有効にした子プロセスで生成します
// （モードはプロセスの起動時に決まります）。
func testNewDigesterKeyDerivationError(t *testing.T) {
	if os.Getenv(fipsOnlyChildEnv) == "1" {
		_, err := security.NewDeviseResetTokenDigester("short")
		if err == nil || !strings.Contains(err.Error(), "鍵の導出に失敗しました") {
			t.Fatalf("NewDeviseResetTokenDigester() error = %v, want 鍵の導出のエラー", err)
		}

		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestDeviseResetTokenDigester$/^生成$")
	cmd.Env = append(os.Environ(), fipsOnlyChildEnv+"=1", "GODEBUG=fips140=only")

	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("子プロセスが失敗しました: %v\n%s", err, out)
	}
}
