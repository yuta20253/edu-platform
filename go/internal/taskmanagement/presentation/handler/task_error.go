package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

// errUnauthenticated は、current user が無い場合の401のエラーです。
type errUnauthenticated struct{}

func (errUnauthenticated) Error() string { return "ログインしてください" }

func (errUnauthenticated) StatusCode() int { return http.StatusUnauthorized }

func (errUnauthenticated) LogLevel() slog.Level { return slog.LevelInfo }

// toAppError は、task-management のエラーを、ステータスを持つエラーにします。
// それ以外のエラーはそのまま返し、500にします。
func toAppError(err error) error {
	if errors.Is(err, application.ErrTaskNotFound) {
		return apperror.NewNotFound(application.ErrTaskNotFound.Error())
	}

	return err
}
