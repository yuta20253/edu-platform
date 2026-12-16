// Package valueobject は authentication Context の Value Object を定義します。
package valueobject

import (
	"errors"
	"strings"
	"unicode"
)

// Email はログインに用いるメールアドレスです。生成時に形式検証済みであることを保証します。
type Email struct {
	value string
}

// NewEmail は前後の空白を取り除き、小文字に統一したうえで形式を検証します。
// 形式は、@をちょうど1つ含み、@の前後がともに空でなく、空白を含まないことです
// （Rails現行の Devise の email_regexp /\A[^@\s]+@[^@\s]+\z/ と同じ）。
func NewEmail(raw string) (Email, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))

	local, domain, found := strings.Cut(normalized, "@")
	if !found || local == "" || domain == "" || strings.Contains(domain, "@") {
		return Email{}, errors.New("メールアドレスの形式が正しくありません")
	}

	if strings.IndexFunc(normalized, unicode.IsSpace) >= 0 {
		return Email{}, errors.New("メールアドレスに空白を含めることはできません")
	}

	return Email{value: normalized}, nil
}

// String はメールアドレスの文字列を返します。
func (e Email) String() string {
	return e.value
}
