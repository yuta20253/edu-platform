package application

import (
	"log/slog"
	"net/http"
	"strings"
)

// ValidationError は、入力の検証の失敗をまとめて返す422のエラーです。
type ValidationError struct {
	errs []error
}

// BadRequestError は、リクエストの形が正しくない400のエラーです。
type BadRequestError struct {
	message string
}

// NewValidationError は、errs の順にメッセージを返す ValidationError を作ります。
func NewValidationError(errs []error) *ValidationError {
	return &ValidationError{errs: errs}
}

// NewBadRequestError は BadRequestError を返します。
func NewBadRequestError(message string) *BadRequestError {
	return &BadRequestError{message: message}
}

// Error は、すべてのメッセージをつなげて返します。
func (e *ValidationError) Error() string { return strings.Join(e.Messages(), "、") }

// StatusCode は422を返します。
func (e *ValidationError) StatusCode() int { return http.StatusUnprocessableEntity }

// LogLevel は slog.LevelInfo を返します。
func (e *ValidationError) LogLevel() slog.Level { return slog.LevelInfo }

// Messages は、レスポンスの errors 配列に入れるメッセージを返します。
//
// 戻り値:
//   - []string: メッセージの一覧
func (e *ValidationError) Messages() []string {
	messages := make([]string, 0, len(e.errs))
	for _, err := range e.errs {
		messages = append(messages, err.Error())
	}

	return messages
}

// Unwrap は、内包するエラーを返します。
func (e *ValidationError) Unwrap() []error { return e.errs }

// Error はメッセージを返します。
func (e *BadRequestError) Error() string { return e.message }

// StatusCode は400を返します。
func (e *BadRequestError) StatusCode() int { return http.StatusBadRequest }

// LogLevel は slog.LevelInfo を返します。
func (e *BadRequestError) LogLevel() slog.Level { return slog.LevelInfo }

// Messages は、レスポンスの errors 配列に入れるメッセージを返します。
//
// 戻り値:
//   - []string: メッセージの一覧
func (e *BadRequestError) Messages() []string { return []string{e.message} }
