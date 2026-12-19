package security_test

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
)

const (
	// bcrypt-ruby 3.1.22（コスト12）が作ったハッシュ。平文は secret1。
	railsHashOfSecret1 = "$2a$12$/mFsp5XQ54LrEnjEEh1S4O43aE.ID6gHo1FnAiJg6zdxrb5kT3qUm"
	// bcrypt-ruby 3.1.22（コスト12）が、"a"を80個並べた平文から作ったハッシュ（先頭72バイトで扱われる）。
	railsHashOf80Bytes = "$2a$12$79l7L.AL.EBZRXGbAtqUn.wou4PknJJt4OR5fxrFlxEco./whYCoS"
)

func TestBcryptPasswordHasher(t *testing.T) {
	t.Run("HashしたものをVerifyが真とする", testHashThenVerify)
	t.Run("異なる平文は偽でエラーなし", testVerifyMismatch)
	t.Run("Railsのbcrypt-rubyが作ったハッシュをVerifyが真とする", testVerifyRailsHash)
	t.Run("ハッシュの形式が不正ならVerifyがエラーを返す", testVerifyMalformedHash)
	t.Run("72バイトを超える平文は先頭72バイトだけが使われる", testTruncatesTo72Bytes)
	t.Run("文字の途中で72バイトを超える平文でも切り詰めて動く", testTruncatesMidCharacter)
}

// HashしたものをVerifyが真とする
func testHashThenVerify(t *testing.T) {
	h := security.NewBcryptPasswordHasher()
	hash, err := h.Hash("secret1")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if cost, costErr := bcrypt.Cost([]byte(hash)); costErr != nil || cost != 12 {
		t.Errorf("cost = %d, err = %v, want 12", cost, costErr)
	}

	if ok, verr := h.Verify(hash, "secret1"); verr != nil || !ok {
		t.Errorf("Verify() = (%v, %v), want (true, nil)", ok, verr)
	}
}

// 異なる平文は偽でエラーなし
func testVerifyMismatch(t *testing.T) {
	h := security.NewBcryptPasswordHasher()
	hash, err := h.Hash("secret1")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	if ok, verr := h.Verify(hash, "other"); verr != nil || ok {
		t.Errorf("Verify() = (%v, %v), want (false, nil)", ok, verr)
	}
}

// Railsのbcrypt-rubyが作ったハッシュをVerifyが真とする
func testVerifyRailsHash(t *testing.T) {
	h := security.NewBcryptPasswordHasher()
	if ok, err := h.Verify(railsHashOfSecret1, "secret1"); err != nil || !ok {
		t.Errorf("Verify() = (%v, %v), want (true, nil)", ok, err)
	}
	if ok, err := h.Verify(railsHashOfSecret1, "secret2"); err != nil || ok {
		t.Errorf("Verify(別の平文) = (%v, %v), want (false, nil)", ok, err)
	}
}

// ハッシュの形式が不正ならVerifyがエラーを返す
func testVerifyMalformedHash(t *testing.T) {
	h := security.NewBcryptPasswordHasher()
	if ok, err := h.Verify("not-a-hash", "secret1"); err == nil || ok {
		t.Errorf("Verify() = (%v, %v), want (false, error)", ok, err)
	}
}

// 72バイトを超える平文は先頭72バイトだけが使われる
func testTruncatesTo72Bytes(t *testing.T) {
	h := security.NewBcryptPasswordHasher()
	first72 := strings.Repeat("a", 72)

	hash, err := h.Hash(first72 + "b")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	// Hash: 73バイト目以降が違っても、先頭72バイトが同じ平文と一致する
	for _, raw := range []string{first72, first72 + "c", first72 + "bcd"} {
		if ok, verr := h.Verify(hash, raw); verr != nil || !ok {
			t.Errorf("Verify(%d文字) = (%v, %v), want (true, nil)", len(raw), ok, verr)
		}
	}
	if ok, verr := h.Verify(hash, strings.Repeat("a", 71)+"b"); verr != nil || ok {
		t.Errorf("Verify(先頭72バイトが違う平文) = (%v, %v), want (false, nil)", ok, verr)
	}

	// Verify: Railsが先頭72バイトで作ったハッシュを、72バイトを超える平文でも照合できる
	for _, raw := range []string{strings.Repeat("a", 80), first72, first72 + "z"} {
		if ok, verr := h.Verify(railsHashOf80Bytes, raw); verr != nil || !ok {
			t.Errorf("Verify(Rails, %d文字) = (%v, %v), want (true, nil)", len(raw), ok, verr)
		}
	}
}

// 文字の途中で72バイトを超える平文でも切り詰めて動く
func testTruncatesMidCharacter(t *testing.T) {
	h := security.NewBcryptPasswordHasher()
	// 「あ」は3バイト。71バイト + 「あ」（3バイト）は、72バイト目が文字の途中になる
	raw := strings.Repeat("a", 71) + "あいう"

	hash, err := h.Hash(raw)
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if ok, verr := h.Verify(hash, raw); verr != nil || !ok {
		t.Errorf("Verify() = (%v, %v), want (true, nil)", ok, verr)
	}
}
