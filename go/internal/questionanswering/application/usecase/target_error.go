// Package usecase は、question-answering Context のUseCaseと、UseCaseが返すApplication Errorを定義します。
package usecase

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
)

// appError は、HTTPステータスとログレベルを持つApplication Errorです。
// Unwrap で元のエラーを辿れます。
type appError struct {
	message string
	status  int
	cause   error
}

func (e *appError) Error() string { return e.message }

func (e *appError) StatusCode() int { return e.status }

func (e *appError) LogLevel() slog.Level { return slog.LevelInfo }

func (e *appError) Unwrap() error { return e.cause }

// toAppError は、タスクか単元が無いエラーを404のApplication Errorにします。
// それ以外はそのまま返します。
func toAppError(err error) error {
	for _, target := range []error{domain.ErrTaskNotFound, domain.ErrUnitNotFound} {
		if errors.Is(err, target) {
			return &appError{message: target.Error(), status: http.StatusNotFound, cause: err}
		}
	}

	return err
}
