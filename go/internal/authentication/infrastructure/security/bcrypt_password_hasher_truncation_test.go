package security_test

import (
	"strings"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
)

// 72バイトを超えるパスワードは、Rails（bcrypt-ruby）と同様に先頭72バイトで扱われる。
func TestBcryptPasswordHasher_Hash_TruncatesAt72Bytes(t *testing.T) {
	h := security.NewBcryptPasswordHasher()

	for _, tt := range truncationCases() {
		t.Run(tt.name, func(t *testing.T) {
			hashed, err := h.Hash(tt.hashed)
			if err != nil {
				t.Fatalf("Hash() error = %v, want nil", err)
			}

			for _, raw := range tt.matches {
				ok, verr := h.Verify(hashed, raw)
				if verr != nil || !ok {
					t.Errorf("Verify(%d バイト) = (%v, %v), want (true, nil)", len(raw), ok, verr)
				}
			}
		})
	}
}

func TestBcryptPasswordHasher_Verify_DiffWithin72Bytes(t *testing.T) {
	h := security.NewBcryptPasswordHasher()

	hashed, err := h.Hash(strings.Repeat("a", 80))
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	raw := strings.Repeat("a", 71) + "b" + strings.Repeat("a", 8)

	ok, err := h.Verify(hashed, raw)
	if err != nil || ok {
		t.Errorf("Verify() = (%v, %v), want (false, nil)", ok, err)
	}
}
