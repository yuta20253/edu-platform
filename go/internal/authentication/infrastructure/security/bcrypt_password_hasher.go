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

// truncate は、平文をバイト列として先頭72バイトに切り詰めます。
//
// 概要:
// 文字の途中で切れても構いません。
//
// 引数:
//   - raw: 平文
//
// 戻り値:
//   - []byte: 切り詰めたバイト列
func truncate(raw string) []byte {
	b := []byte(raw)
	if len(b) > maxBcryptBytes {
		return b[:maxBcryptBytes]
	}

	return b
}

// Hash は、先頭72バイトに切り詰めた平文をハッシュ化します。
//
// 概要:
// internal/shared/password.Hash へ委譲します。
//
// 引数:
//   - raw: 平文のパスワード
//
// 戻り値:
//   - string: ハッシュ
//   - error: 失敗の内容
func (*BcryptPasswordHasher) Hash(raw string) (string, error) {
	return password.Hash(string(truncate(raw)))
}

// Verify は、ハッシュと平文を照合します。
//
// 概要:
// 不一致はエラーにしません。
//
// 引数:
//   - hash: ハッシュ
//   - raw: 平文のパスワード
//
// 戻り値:
//   - bool: 一致すれば真
//   - error: 失敗の内容
//
// エラー:
//   - 照合のエラー: ハッシュの形式不正など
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
