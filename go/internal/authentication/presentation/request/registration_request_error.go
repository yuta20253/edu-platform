package request

import (
	"log/slog"
	"net/http"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// missingUserError は、user キーが無いときの400のエラーです。
type missingUserError struct{}

// StatusCode は400を返します。
func (missingUserError) StatusCode() int { return http.StatusBadRequest }

// LogLevel は slog.LevelInfo を返します。
func (missingUserError) LogLevel() slog.Level { return slog.LevelInfo }

func (missingUserError) Error() string { return missingUserMessage }

// signUpValidationError は、422を返し、errors に入力エラーの文言をすべて並べるエラーです。
type signUpValidationError struct {
	*apperror.ValidationError
	messages []string
}

// Messages は、入力エラーの文言を返します。
func (e *signUpValidationError) Messages() []string { return e.messages }

func newSignUpValidationError(fields []apperror.FieldError) *signUpValidationError {
	messages := make([]string, 0, len(fields))
	for _, field := range fields {
		messages = append(messages, field.Message)
	}

	return &signUpValidationError{ValidationError: apperror.NewValidation(fields), messages: messages}
}
