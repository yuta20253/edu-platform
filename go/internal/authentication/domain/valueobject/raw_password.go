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

// ValidateLength は文字数（バイト数ではない）が6文字以上128文字以内であることを検証します。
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

// Matches は確認用パスワードと一致するかを返します。
func (p RawPassword) Matches(confirmation RawPassword) bool {
	return p.value == confirmation.value
}

// Reveal は平文のパスワードを返します（Red 用の仮実装。String の置き換えは実装で行う）。
func (p RawPassword) Reveal() string {
	return p.value
}

// String は平文のパスワードを返します。ログに出力しないでください。
func (p RawPassword) String() string {
	return p.value
}
