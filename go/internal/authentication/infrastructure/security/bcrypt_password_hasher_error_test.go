package security_test

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
)

func TestBcryptPasswordHasher_Hash_Error(t *testing.T) {
	h := security.NewBcryptPasswordHasher()

	tests := []struct {
		name    string
		raw     string
		wantErr bool
	}{
		{name: "72バイトちょうどはハッシュ化できる", raw: strings.Repeat("a", 72)},
		{name: "72バイトを超えるとエラーになる", raw: strings.Repeat("a", 73), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := h.Hash(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Hash() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr {
				return
			}

			if got != "" || !errors.Is(err, bcrypt.ErrPasswordTooLong) {
				t.Errorf("Hash() = (%q, %v), want (空文字, ErrPasswordTooLong)", got, err)
			}
		})
	}
}
