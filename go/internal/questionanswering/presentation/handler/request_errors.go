package handler

import (
	"log/slog"
	"net/http"
)

// errUnauthenticated は、current user が無い場合の401のエラーです。
type errUnauthenticated struct{}

func (errUnauthenticated) Error() string { return "ログインしてください" }

// StatusCode は401を返します。
func (errUnauthenticated) StatusCode() int { return http.StatusUnauthorized }

// LogLevel は slog.LevelInfo を返します。
func (errUnauthenticated) LogLevel() slog.Level { return slog.LevelInfo }

// errAnsweredQuestionIDsMissing は、answered_question_ids が配列やハッシュの形で送られ、
// 文字列として読めない場合の400のエラーです。
type errAnsweredQuestionIDsMissing struct{}

func (errAnsweredQuestionIDsMissing) Error() string {
	return "必須パラメータ「answered_question_ids」がありません"
}

// StatusCode は400を返します。
func (errAnsweredQuestionIDsMissing) StatusCode() int { return http.StatusBadRequest }

// LogLevel は slog.LevelInfo を返します。
func (errAnsweredQuestionIDsMissing) LogLevel() slog.Level { return slog.LevelInfo }

// errMalformedBody は、リクエストボディが読めない場合の422のエラーです。
type errMalformedBody struct{ cause error }

func (errMalformedBody) Error() string { return "リクエストの形式が正しくありません" }

// StatusCode は422を返します。
func (errMalformedBody) StatusCode() int { return http.StatusUnprocessableEntity }

// LogLevel は slog.LevelInfo を返します。
func (errMalformedBody) LogLevel() slog.Level { return slog.LevelInfo }

// Unwrap は、読み込みに失敗した原因を返します。
func (e errMalformedBody) Unwrap() error { return e.cause }
