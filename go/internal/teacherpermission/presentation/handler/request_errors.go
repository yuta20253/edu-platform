package handler

import (
	"log/slog"
	"net/http"
)

const (
	unauthenticatedMessage = "ログインしてください"
	missingKeyMessage      = "必須パラメータ「teacher_permission」がありません"
	malformedBodyMessage   = "リクエストの形式が正しくありません"
)

// missingKeyError は、teacher_permission キーが無いときの400のエラーです。
type missingKeyError struct{}

func (missingKeyError) Error() string { return missingKeyMessage }

func (missingKeyError) StatusCode() int { return http.StatusBadRequest }

func (missingKeyError) LogLevel() slog.Level { return slog.LevelInfo }

// malformedBodyError は、本文がJSONとして読めないときの400のエラーです。
type malformedBodyError struct{}

func (malformedBodyError) Error() string { return malformedBodyMessage }

func (malformedBodyError) StatusCode() int { return http.StatusBadRequest }

func (malformedBodyError) LogLevel() slog.Level { return slog.LevelInfo }

// unauthorizedError は、ログインしていないことを表す401のエラーです。
type unauthorizedError struct{}

func (unauthorizedError) Error() string { return unauthenticatedMessage }

func (unauthorizedError) StatusCode() int { return http.StatusUnauthorized }

func (unauthorizedError) LogLevel() slog.Level { return slog.LevelInfo }
