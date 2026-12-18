// Package valueobject は authentication Context の Value Object を定義します。
package valueobject

import (
	"errors"
	"strings"
)

// asciiSpaces は、Ruby の \s と String#strip が空白とみなす ASCII の文字です。
// NBSP（U+00A0）や全角空白などの Unicode の空白は含みません。
const asciiSpaces = " \t\r\n\f\v"

// Email はログインに用いるメールアドレスです。生成時に形式検証済みであることを保証します。
type Email struct {
	value string
}

// NewEmail は前後の空白を取り除き、小文字に統一したうえで形式を検証します。
// 形式は、@をちょうど1つ含み、@の前後がともに空でなく、空白を含まないことです
// （Devise の email_regexp /\A[^@\s]+@[^@\s]+\z/ と同じ）。
// Ruby の \s と同じく、空白とみなすのは ASCII の空白（スペース・タブ・改行・改ページ・垂直タブ）だけで、
// NBSP や全角空白は空白とみなさず、取り除きもしない（Rails で登録できたメールアドレスをそのまま受け付けるため）。
func NewEmail(raw string) (Email, error) {
	normalized := strings.ToLower(strings.Trim(raw, asciiSpaces))

	local, domain, found := strings.Cut(normalized, "@")
	if !found || local == "" || domain == "" || strings.Contains(domain, "@") {
		return Email{}, errors.New("メールアドレスの形式が正しくありません")
	}

	if strings.ContainsAny(normalized, asciiSpaces) {
		return Email{}, errors.New("メールアドレスに空白を含めることはできません")
	}

	return Email{value: normalized}, nil
}

// String はメールアドレスの文字列を返します。
func (e Email) String() string {
	return e.value
}
