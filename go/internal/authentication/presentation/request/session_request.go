// Package request は authentication Context のリクエスト本文の型と、入力の形式検証を定義します。
package request

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"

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
// HTML標準のメールアドレスの形式と同じ規則で、@の前後とも ASCII の英数字・記号だけを許します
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

// UnmarshalJSON は、email・password を文字列として読みます。
// 文字列以外（数値・真偽値など）は JSON 上の表記のまま文字列に変換し、null と省略は空文字にします。
// 型の不一致をデコードエラーにせず、形式の検証で入力エラーにするためです。
func (r *LoginRequest) UnmarshalJSON(data []byte) error {
	var raw struct {
		Email    json.RawMessage `json:"email"`
		Password json.RawMessage `json:"password"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	r.Email = rawToString(raw.Email)
	r.Password = rawToString(raw.Password)

	return nil
}

// rawToString は、JSONの値を文字列にします。
//
// 引数:
//   - raw: JSONの値
//
// 戻り値:
//   - string: 文字列はその内容、null・省略は空文字、それ以外は JSON 上の表記
func rawToString(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return ""
	}

	var str string
	if json.Unmarshal(trimmed, &str) == nil {
		return str
	}

	return string(trimmed)
}

// loginValidationError は、422を返し、errors に入力エラーの文言をすべて並べるエラーです。
type loginValidationError struct {
	*apperror.ValidationError
	messages []string
}

// Messages は、入力エラーの文言を返します。
//
// 戻り値:
//   - []string: 文言の一覧
func (e *loginValidationError) Messages() []string { return e.messages }

// Validate は、bindErr と、メールアドレスの形式を検証します。
//
// 概要:
// メールアドレスが未入力のときは「入力してください」と「不正です」の両方、
// 形式が不正なときは「不正です」だけを返します。
// email・password は、空白（全角空白・タブ・改行を含む）だけの値も未入力として扱います。
// 形式の検証と照合には、トリムしない元の値を使います。
// 本文が空（io.EOF）と、最上位がオブジェクトでない場合（配列・文字列など。*json.UnmarshalTypeError）は、
// 空のリクエストとして、すべて未入力として検証を続けます。
// JSONとして読めない場合は、バインドのエラーの内容を1件の入力エラーにします。
//
// 引数:
//   - bindErr: ShouldBindJSON の結果。成功なら nil
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 422: 入力に不備がある
func (r LoginRequest) Validate(bindErr error) error {
	var (
		fieldErrs validator.ValidationErrors
		typeErr   *json.UnmarshalTypeError
	)
	if bindErr != nil && !errors.As(bindErr, &fieldErrs) && !errors.As(bindErr, &typeErr) &&
		!errors.Is(bindErr, io.EOF) {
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

	if strings.TrimSpace(r.Email) == "" {
		add(fieldEmail, emailBlankMessage)
	}
	if !emailFormat.MatchString(r.Email) {
		add(fieldEmail, emailInvalidMessage)
	}
	if strings.TrimSpace(r.Password) == "" {
		add(fieldPassword, passwordBlankMessage)
	}

	if len(fields) == 0 {
		return nil
	}

	return &loginValidationError{ValidationError: apperror.NewValidation(fields), messages: messages}
}
