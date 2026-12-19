// Package request は authentication Context のリクエスト本文の型と、入力の形式検証を定義します。
package request

import (
	"errors"
	"regexp"

	"github.com/go-playground/validator/v10"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// 入力エラーのメッセージです。
const (
	emailBlankMessage    = "メールアドレスを入力してください"
	emailInvalidMessage  = "メールアドレスが不正です"
	passwordBlankMessage = "パスワードを入力してください"
)

// FieldError.Field の値です（JSONのキーと同じ）。
const (
	fieldEmail    = "email"
	fieldPassword = "password"
)

// emailPattern は、ログインのメールアドレスの形式です。
// Rubyの URI::MailTo::EMAIL_REGEXP と同じ規則で、@の前後とも ASCII の英数字・記号だけを許します
// （a@b・user@localhost・.a@b.com・a.@b.com は通り、日本語・引用符・空白を含むものは通りません）。
// \A・\z は、Go の regexp でも文字列全体への一致を表します。
// binding:"email" は a@b などを拒否し、既存のアカウントがログインできなくなるため使いません。
const emailPattern = `\A[a-zA-Z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+` +
	`@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?` +
	`(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*\z`

var emailFormat = regexp.MustCompile(emailPattern)

// LoginRequest は、ログインのリクエスト本文です。
// 必須は binding:"required" で、メールアドレスの形式は Validate で検証します。
type LoginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// loginValidationError は、422を返し、errors に入力エラーの文言をすべて並べるエラーです。
type loginValidationError struct {
	*apperror.ValidationError
	messages []string
}

// Messages は、入力エラーの文言を返します。
func (e *loginValidationError) Messages() []string { return e.messages }

// Validate は、bindErr（ShouldBindJSON の結果。成功なら nil）と、メールアドレスの形式を検証します。
// 入力に不備があれば、422のエラーを返します。
// メールアドレスが未入力のときは「入力してください」と「不正です」の両方、
// 形式が不正なときは「不正です」だけを返します。
// JSONとして読めない場合は、バインドのエラーの内容を1件の入力エラーにします。
func (r LoginRequest) Validate(bindErr error) error {
	var fieldErrs validator.ValidationErrors
	if bindErr != nil && !errors.As(bindErr, &fieldErrs) {
		return apperror.NewValidation([]apperror.FieldError{{Message: bindErr.Error()}})
	}

	var (
		fields   []apperror.FieldError
		messages []string
	)

	add := func(field, message string) {
		fields = append(fields, apperror.FieldError{Field: field, Message: message})
		messages = append(messages, message)
	}

	if r.Email == "" {
		add(fieldEmail, emailBlankMessage)
	}
	if !emailFormat.MatchString(r.Email) {
		add(fieldEmail, emailInvalidMessage)
	}
	if r.Password == "" {
		add(fieldPassword, passwordBlankMessage)
	}

	if len(fields) == 0 {
		return nil
	}

	return &loginValidationError{ValidationError: apperror.NewValidation(fields), messages: messages}
}
