package valueobject

import (
	"errors"
	"unicode/utf8"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
)

const (
	minPasswordLength = 6
	maxPasswordLength = 128
)

// RawPassword は平文のパスワードです。
type RawPassword struct {
	value string
}

// NewRawPassword は未入力でないことのみを検証します。
// 文字数は検証しません（ログインで使うため）。登録・パスワードリセットでは ValidateLength を呼びます。
func NewRawPassword(raw string) (RawPassword, error) {
	if raw == "" {
		return RawPassword{}, errors.New("パスワードを入力してください")
	}

	return RawPassword{value: raw}, nil
}

// ValidateLength は、文字数（バイト数ではない）が6文字以上128文字以内であることを検証します。
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrPasswordTooShort: 6文字未満
//   - ErrPasswordTooLong: 128文字を超える
func (p RawPassword) ValidateLength() error {
	n := utf8.RuneCountInString(p.value)

	switch {
	case n < minPasswordLength:
		return domainerrors.ErrPasswordTooShort
	case n > maxPasswordLength:
		return domainerrors.ErrPasswordTooLong
	default:
		return nil
	}
}

// Matches は、確認用パスワードと一致するかを返します。
//
// 引数:
//   - confirmation: 確認用パスワード
//
// 戻り値:
//   - bool: 一致すれば真
func (p RawPassword) Matches(confirmation RawPassword) bool {
	return p.value == confirmation.value
}

// redacted は、書式指定子やログで RawPassword を出力したときに表示する文字列です。
const redacted = "[REDACTED]"

// Reveal は、平文のパスワードを返します。
//
// 概要:
// ハッシュ化・照合のために渡す箇所だけが呼びます。
//
// 戻り値:
//   - string: 平文のパスワード
func (p RawPassword) Reveal() string {
	return p.value
}

// String は、%v・%s やログ出力で平文が漏れないよう、伏せた文字列を返します。
func (p RawPassword) String() string {
	return redacted
}

// GoString は、%#v で平文が漏れないよう、伏せた文字列を返します。
//
// 戻り値:
//   - string: 伏せた文字列
func (p RawPassword) GoString() string {
	return redacted
}
