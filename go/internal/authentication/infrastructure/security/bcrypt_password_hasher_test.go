package security_test

import (
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
	"github.com/yuta20253/edu-platform/go/internal/shared/password"
)

func TestBcryptPasswordHasher_Hash(t *testing.T) {
	h := security.NewBcryptPasswordHasher()

	got, err := h.Hash("secret1")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	cost, err := bcrypt.Cost([]byte(got))
	if err != nil || cost != 12 {
		t.Errorf("cost = %d, err = %v, want 12", cost, err)
	}

	if cmpErr := bcrypt.CompareHashAndPassword([]byte(got), []byte("secret1")); cmpErr != nil {
		t.Errorf("生成したハッシュが平文と一致しません: %v", cmpErr)
	}

	shared, err := password.Hash("secret1")
	if err != nil {
		t.Fatalf("password.Hash() error = %v", err)
	}

	if ok, verr := h.Verify(shared, "secret1"); verr != nil || !ok {
		t.Errorf("shared/password.Hash の結果を検証できません: (%v, %v)", ok, verr)
	}
}

func TestBcryptPasswordHasher_Verify(t *testing.T) {
	// Deviseが生成するハッシュは $2a$ 形式。同じ形式（コストのみ小さくした）で互換を確認する
	devise, err := bcrypt.GenerateFromPassword([]byte("secret1"), 4)
	if err != nil || !strings.HasPrefix(string(devise), "$2a$") {
		t.Fatalf("テスト用ハッシュの生成に失敗しました: %q %v", devise, err)
	}

	tests := []struct {
		name    string
		hash    string
		raw     string
		want    bool
		wantErr bool
	}{
		{name: "一致すればtrue", hash: string(devise), raw: "secret1", want: true},
		{name: "不一致ならfalseでエラーなし", hash: string(devise), raw: "other"},
		{name: "ハッシュの形式が不正ならエラー", hash: "not-a-hash", raw: "secret1", wantErr: true},
	}

	h := security.NewBcryptPasswordHasher()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := h.Verify(tt.hash, tt.raw)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Errorf("Verify() = (%v, %v), want (%v, wantErr %v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
