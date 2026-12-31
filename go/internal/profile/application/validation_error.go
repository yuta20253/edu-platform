package application

import (
	"log/slog"
	"net/http"
	"strings"
)

// ProfileValidationError は、失敗した検証を順に集めた422のエラーです。
type ProfileValidationError struct {
	errs []error
}

// NewProfileValidationError は、errs を集めた ProfileValidationError を返します。
func NewProfileValidationError(errs []error) *ProfileValidationError {
	return &ProfileValidationError{errs: errs}
}

// Error は、メッセージを順に「、」で連ねた文字列を返します。
func (e *ProfileValidationError) Error() string {
	return strings.Join(e.Messages(), "、")
}

// Messages は、集めたエラーのメッセージを集めた順に返します。
//
// 戻り値:
//   - []string: メッセージの一覧
func (e *ProfileValidationError) Messages() []string {
	msgs := make([]string, 0, len(e.errs))
	for _, err := range e.errs {
		msgs = append(msgs, err.Error())
	}

	return msgs
}

// Unwrap は、集めたエラーを返します。errors.Is で個々のエラーを判定できます。
func (e *ProfileValidationError) Unwrap() []error { return e.errs }

// StatusCode は422を返します。
func (e *ProfileValidationError) StatusCode() int { return http.StatusUnprocessableEntity }

// LogLevel は slog.LevelInfo を返します。
func (e *ProfileValidationError) LogLevel() slog.Level { return slog.LevelInfo }
