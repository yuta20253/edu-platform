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

// Hash は internal/shared/password.Hash へ委譲します。
func (*BcryptPasswordHasher) Hash(raw string) (string, error) {
	hashed, err := password.Hash(raw)
	if err != nil {
		return "", fmt.Errorf("パスワードのハッシュ化に失敗しました: %w", err)
	}

	return hashed, nil
}

// Verify は hash と平文を照合します。不一致は (false, nil)、ハッシュの形式不正などは error です。
func (*BcryptPasswordHasher) Verify(hash, raw string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(raw))
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("パスワードハッシュの照合に失敗しました: %w", err)
	}

	return true, nil
}
