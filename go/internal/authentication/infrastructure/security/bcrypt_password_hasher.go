// Package security は認証の技術アダプタ（パスワードハッシュなど）を提供します。
package security

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/yuta20253/edu-platform/go/internal/shared/password"
)

// maxBcryptBytes は、bcrypt が扱う平文の最大バイト数です。
// Rails（bcrypt-ruby）は72バイトを超える平文をエラーにせず先頭72バイトで扱うため、
// 既存のハッシュと互換にするよう、Hash・Verify とも同じ切り詰めをします。
const maxBcryptBytes = 72

// BcryptPasswordHasher は service.PasswordHasher の bcrypt 実装です。
// ハッシュ方式は、既存（Rails現行）と同じ bcrypt・コスト12・pepperなしです。
type BcryptPasswordHasher struct{}

// NewBcryptPasswordHasher は BcryptPasswordHasher を返します。
func NewBcryptPasswordHasher() *BcryptPasswordHasher {
	return &BcryptPasswordHasher{}
}

// truncate は、平文をバイト列として先頭72バイトに切り詰めます（文字の途中で切れても構いません）。
func truncate(raw string) []byte {
	b := []byte(raw)
	if len(b) > maxBcryptBytes {
		return b[:maxBcryptBytes]
	}

	return b
}

// Hash は、先頭72バイトに切り詰めた平文を internal/shared/password.Hash へ委譲してハッシュ化します。
func (*BcryptPasswordHasher) Hash(raw string) (string, error) {
	return password.Hash(string(truncate(raw)))
}

// Verify は、ハッシュと平文を照合します。不一致は (false, nil)、ハッシュの形式不正などは error です。
func (*BcryptPasswordHasher) Verify(hash, raw string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), truncate(raw))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("パスワードハッシュの照合に失敗しました: %w", err)
	}

	return true, nil
}
