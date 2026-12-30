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
