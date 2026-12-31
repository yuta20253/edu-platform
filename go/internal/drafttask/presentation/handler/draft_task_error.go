package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// requestError は、利用者に返すメッセージを持つエラーです。
type requestError struct {
	status   int
	messages []string
}

var (
	errUnauthenticated  = newRequestError(http.StatusUnauthorized, "ログインしてください")
	errMissingDraftTask = newRequestError(
		http.StatusBadRequest, "必須パラメータ「draft_task」がありません")
	errMalformedBody = newRequestError(http.StatusBadRequest, "リクエストの形式が正しくありません")
)

func (e *requestError) Error() string { return strings.Join(e.messages, "、") }

// StatusCode は、レスポンスのステータスを返します。
func (e *requestError) StatusCode() int { return e.status }

// LogLevel は slog.LevelInfo を返します。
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

// toAppError は、draft-task のエラーを、ステータスを持つエラーにします。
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
//   - 404: err が ErrDraftTaskNotFound
func toAppError(err error) error {
	if errors.Is(err, application.ErrDraftTaskNotFound) {
		return apperror.NewNotFound(application.ErrDraftTaskNotFound.Error())
	}

	return err
}

// unjoin は、errors.Join でまとめたエラーを、個々のエラーに分けます。
//
// 引数:
//   - err: まとめたエラー
//
// 戻り値:
//   - []error: 個々のエラー。まとめていないエラーは1件、nil は nil
func unjoin(err error) []error {
	if err == nil {
		return nil
	}

	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		return joined.Unwrap()
	}

	return []error{err}
}
