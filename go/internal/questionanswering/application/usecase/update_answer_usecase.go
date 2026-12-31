package usecase

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

func toAnswerResult(j valueobject.Judgement) dto.AnswerResult {
	return dto.AnswerResult{
		SelectedAnswer: j.SelectedAnswer(),
		CorrectAnswer:  j.CorrectAnswer(),
		IsCorrect:      j.IsCorrect(),
	}
}

// toAnswerTargetError は、解答の対象が正しくないエラーを422のApplication Errorにします。
// それ以外はそのまま返します。
func toAnswerTargetError(err error) error {
	switch {
	case errors.Is(err, domain.ErrTaskNotFound):
		return unprocessable(domain.ErrInvalidTask)
	case errors.Is(err, domain.ErrUnitNotFound):
		return unprocessable(domain.ErrInvalidUnit)
	case errors.Is(err, domain.ErrInvalidQuestion):
		return unprocessable(domain.ErrInvalidQuestion)
	case errors.Is(err, domain.ErrInvalidQuestionChoice):
		return unprocessable(domain.ErrInvalidQuestionChoice)
	}

	return err
}

func unprocessable(target error) error {
	return &appError{
		message: target.Error(), status: http.StatusUnprocessableEntity, cause: target,
	}
}

// inputError は、入力の失敗をまとめた422のApplication Errorです。
type inputError struct{ errs []error }

func (e *inputError) Error() string { return strings.Join(e.Messages(), "、") }

func (e *inputError) StatusCode() int { return http.StatusUnprocessableEntity }

func (e *inputError) LogLevel() slog.Level { return slog.LevelInfo }

func (e *inputError) Unwrap() []error { return e.errs }

// Messages は、失敗のメッセージを検証の順に返します。
func (e *inputError) Messages() []string {
	messages := make([]string, 0, len(e.errs))
	for _, err := range e.errs {
		messages = append(messages, err.Error())
	}

	return messages
}
