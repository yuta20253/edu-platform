package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
)

// errUnauthenticated は、current user が無い場合の401のエラーです。
type errUnauthenticated struct{}

// errAlreadyCompleted は、完了済みの学習ログを完了にしようとした場合の422のエラーです。
type errAlreadyCompleted struct{}

func (errUnauthenticated) Error() string { return "ログインしてください" }

// StatusCode は401を返します。
func (errUnauthenticated) StatusCode() int { return http.StatusUnauthorized }

// LogLevel は slog.LevelInfo を返します。
func (errUnauthenticated) LogLevel() slog.Level { return slog.LevelInfo }

func (errAlreadyCompleted) Error() string { return application.ErrAlreadyCompleted.Error() }

// StatusCode は422を返します。
func (errAlreadyCompleted) StatusCode() int { return http.StatusUnprocessableEntity }

// LogLevel は slog.LevelInfo を返します。
func (errAlreadyCompleted) LogLevel() slog.Level { return slog.LevelInfo }

// toAppError は、study-log のエラーを、ステータスを持つエラーにします。
//
// 概要:
// それ以外のエラーはそのまま返し、500にします。
//
// 引数:
//   - err: 変換するエラー
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 404: タスク・単元・学習ログが無い
//   - 422: 完了済み
func toAppError(err error) error {
	for _, notFound := range []error{
		application.ErrTaskNotFound,
		application.ErrUnitNotFound,
		application.ErrStudyLogNotFound,
	} {
		if errors.Is(err, notFound) {
			return apperror.NewNotFound(notFound.Error())
		}
	}
	if errors.Is(err, application.ErrAlreadyCompleted) {
		return errAlreadyCompleted{}
	}

	return err
}
