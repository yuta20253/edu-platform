// Package password はパスワードのハッシュ化を提供します。
// 既存のパスワードハッシュ（bcrypt・コスト12・pepperなし）と互換のハッシュを生成し、
// 既存のハッシュ・本パッケージで生成したハッシュのどちらも同じ方法で検証できるようにします。
package password

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// cost はbcryptのコストです。既存のパスワードハッシュと同じ値にします。
const cost = 12

// Hash は、平文のパスワードをbcryptでハッシュ化します。
//
// 概要:
// 同じ入力でも毎回異なるハッシュになります。
//
// 引数:
//   - plain: 平文のパスワード
//
// 戻り値:
//   - string: ハッシュ
//   - error: 失敗の内容
func Hash(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), cost)
	if err != nil {
		return "", fmt.Errorf("パスワードのハッシュ化に失敗しました: %w", err)
	}

	return string(hashed), nil
}
