// Package security は認証の技術アダプタ（パスワードハッシュ・JWT・ダイジェスト・乱数）を提供します。
package security

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"

	"github.com/yuta20253/edu-platform/go/internal/shared/password"
)

// BcryptPasswordHasher は service.PasswordHasher の bcrypt 実装です。
// ハッシュ方式は既存（Rails現行）と同じ bcrypt・コスト12・pepperなしで、既存のハッシュと互換です。
type BcryptPasswordHasher struct{}

// NewBcryptPasswordHasher は BcryptPasswordHasher を返します。
func NewBcryptPasswordHasher() *BcryptPasswordHasher {
	return &BcryptPasswordHasher{}
}

// maxBcryptBytes は bcrypt が扱う平文の最大バイト数です。
// Rails（bcrypt-ruby）は72バイトを超える平文を先頭72バイトで扱う（エラーにしない）ため、
// 既存ユーザーのハッシュと互換にするよう Hash・Verify とも同じ切り詰めをします。
// なお、この切り詰めは③に記述がない補足判断です。
const maxBcryptBytes = 72

// truncate は平文をバイト列として先頭72バイトに切り詰めます（文字の途中で切れても構いません）。
func truncate(raw string) []byte {
	b := []byte(raw)
	if len(b) > maxBcryptBytes {
		return b[:maxBcryptBytes]
	}

	return b
}

// Hash は先頭72バイトに切り詰めた平文を internal/shared/password.Hash へ委譲します。
func (*BcryptPasswordHasher) Hash(raw string) (string, error) {
	hashed, err := password.Hash(string(truncate(raw)))
	if err != nil {
		return "", fmt.Errorf("パスワードのハッシュ化に失敗しました: %w", err)
	}

	return hashed, nil
}

// Verify は hash と平文を照合します。不一致は (false, nil)、ハッシュの形式不正などは error です。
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
