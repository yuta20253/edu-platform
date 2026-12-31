// Package usecase は、question-answering Context のUseCaseと、UseCaseが返すApplication Errorを定義します。
package usecase

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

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
//
// 概要:
// それ以外はそのまま返します。
//
// 引数:
//   - err: 変換するエラー
//
// 戻り値:
//   - error: 失敗の内容
func toAppError(err error) error {
	for _, target := range []error{domain.ErrTaskNotFound, domain.ErrUnitNotFound} {
		if errors.Is(err, target) {
			return &appError{message: target.Error(), status: http.StatusNotFound, cause: err}
		}
	}

	return err
}

// toAnswerTargetError は、解答の対象が正しくないエラーを422のApplication Errorにします。
//
// 概要:
// それ以外はそのまま返します。
//
// 引数:
//   - err: 変換するエラー
//
// 戻り値:
//   - error: 失敗の内容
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
//
// 戻り値:
//   - []string: 失敗のメッセージの一覧
func (e *inputError) Messages() []string {
	messages := make([]string, 0, len(e.errs))
	for _, err := range e.errs {
		messages = append(messages, err.Error())
	}

	return messages
}
