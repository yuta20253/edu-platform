package usecase

import (
	"errors"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// パスワード更新の失敗のうち、Domain Error の文言を置き換えて返すものの文言です。
const (
	invalidResetTokenMessage = "リセットトークンが不正です"
	outdatedResetTokenText   = "リセットトークンの有効期限が切れています"
	newPasswordMismatchText  = "新しいパスワード（確認）と一致しません"
)

// passwordResetMessages は、422にする Domain Error と置き換え後の文言です。空なら元の文言を使います。
var passwordResetMessages = []struct {
	err     error
	message string
}{
	{domainerrors.ErrResetTokenNotFound, invalidResetTokenMessage},
	{domainerrors.ErrResetTokenExpired, outdatedResetTokenText},
	{domainerrors.ErrResetTokenNotIssued, outdatedResetTokenText},
	{domainerrors.ErrPasswordConfirmationMismatch, newPasswordMismatchText},
	{domainerrors.ErrPasswordTooShort, ""},
	{domainerrors.ErrPasswordTooLong, ""},
}

// passwordResetValidationError は、422を返し、errors に違反の文言をすべて並べるエラーです。
// errors.Is で元の違反を辿れます。
type passwordResetValidationError struct {
	*apperror.ValidationError
	messages []string
	causes   []error
}

// Messages は、違反の文言を返します。
//
// 戻り値:
//   - []string: 文言の一覧
func (e *passwordResetValidationError) Messages() []string { return e.messages }

// Unwrap は、元の違反を返します。
func (e *passwordResetValidationError) Unwrap() []error { return e.causes }

// newPasswordResetError は、違反の一覧から passwordResetValidationError を作ります。
func newPasswordResetError(causes ...error) *passwordResetValidationError {
	messages := make([]string, 0, len(causes))
	fields := make([]apperror.FieldError, 0, len(causes))

	for _, cause := range causes {
		message := passwordResetMessage(cause)
		messages = append(messages, message)
		fields = append(fields, apperror.FieldError{Message: message})
	}

	return &passwordResetValidationError{
		ValidationError: apperror.NewValidation(fields), messages: messages, causes: causes,
	}
}

func passwordResetMessage(cause error) string {
	for _, m := range passwordResetMessages {
		if errors.Is(cause, m.err) && m.message != "" {
			return m.message
		}
	}

	return cause.Error()
}

// toPasswordResetError は、Domain Error を422のエラーにします。
//
// 概要:
// それ以外はそのまま返します。
//
// 引数:
//   - err: 変換するエラー
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 422: err がパスワード再設定の Domain Error か入力の違反
func toPasswordResetError(err error) error {
	var validation *passwordResetValidationError
	if errors.As(err, &validation) {
		return err
	}

	for _, m := range passwordResetMessages {
		if errors.Is(err, m.err) {
			return newPasswordResetError(m.err)
		}
	}

	return err
}
