package security_test

import (
	"strings"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
)

// 72バイトを超えるパスワードは、Rails（bcrypt-ruby）と同様に先頭72バイトで扱われる。
func TestBcryptPasswordHasher_Hash_TruncatesAt72Bytes(t *testing.T) {
	h := security.NewBcryptPasswordHasher()

	// "あ"は3バイトなので、24文字で72バイト。25文字目の"あ"は73〜75バイト目。
	multibyte := strings.Repeat("あ", 25)
	// 71バイト + "あ"の1バイト目で72バイト目が文字の途中になる。
	midChar := strings.Repeat("a", 71) + "あ"

	tests := []struct {
		name    string
		hashed  string
		matches []string
	}{
		{
			name:   "80バイト",
			hashed: strings.Repeat("a", 80),
			matches: []string{
				strings.Repeat("a", 80),                          // (a) 同じパスワード
				strings.Repeat("a", 72),                          // (b) 先頭72バイトだけ
				strings.Repeat("a", 72) + strings.Repeat("b", 8), // (c) 73バイト目以降が違う
			},
		},
		{
			name:   "73バイト",
			hashed: strings.Repeat("a", 73),
			matches: []string{
				strings.Repeat("a", 73),
				strings.Repeat("a", 72),
				strings.Repeat("a", 72) + "b",
			},
		},
		{
			name:   "128バイト",
			hashed: strings.Repeat("a", 128),
			matches: []string{
				strings.Repeat("a", 128),
				strings.Repeat("a", 72),
				strings.Repeat("a", 72) + strings.Repeat("c", 56),
			},
		},
		{
			name:   "マルチバイト文字の途中で72バイトに達する",
			hashed: midChar,
			matches: []string{
				midChar,
				strings.Repeat("a", 71) + "い", // "あ"と"い"は1バイト目が同じ(0xE3)
				midChar[:72],
			},
		},
		{
			name:   "マルチバイト文字が73バイト目以降にかかる",
			hashed: multibyte,
			matches: []string{
				multibyte,
				strings.Repeat("あ", 24),
				strings.Repeat("あ", 24) + "い",
			},
		},
	}

	for _, tt := range tests {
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
