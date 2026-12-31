package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// requestError は、利用者に返すメッセージを持つエラーです。
type requestError struct {
	status   int
	messages []string
}

func (e *requestError) Error() string { return strings.Join(e.messages, "、") }

func (e *requestError) StatusCode() int { return e.status }

func (e *requestError) LogLevel() slog.Level { return slog.LevelInfo }

// Messages は、レスポンスの errors 配列に入れるメッセージを返します。
//
// 戻り値:
//   - []string: メッセージの一覧
func (e *requestError) Messages() []string { return e.messages }

func newRequestError(status int, messages ...string) *requestError {
	return &requestError{status: status, messages: messages}
}

func unprocessable(messages ...string) *requestError {
	return newRequestError(http.StatusUnprocessableEntity, messages...)
}

var (
	errUnauthenticated = newRequestError(http.StatusUnauthorized, "ログインしてください")
	errMissingGoal     = newRequestError(http.StatusBadRequest, "必須パラメータ「goal」がありません")
	errMalformedBody   = newRequestError(http.StatusBadRequest, "リクエストの形式が正しくありません")
)

// toAppError は、goal-management のエラーを、ステータスを持つエラーにします。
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
//   - 404: err が ErrGoalNotFound
//   - 422: err が ErrGoalHasActiveTasks
func toAppError(err error) error {
	switch {
	case errors.Is(err, application.ErrGoalNotFound):
		return apperror.NewNotFound(application.ErrGoalNotFound.Error())
	case errors.Is(err, application.ErrGoalHasActiveTasks):
		return unprocessable(application.ErrGoalHasActiveTasks.Error())
	}

	return err
}
