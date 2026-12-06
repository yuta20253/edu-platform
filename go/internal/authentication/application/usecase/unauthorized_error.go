// Package usecase は authentication Context のUseCaseと、UseCaseが利用側で定義するInterfaceを定義します。
package usecase

import (
	"log/slog"
	"net/http"
)

// UnauthorizedError はRails現行が401を返すエラーを表す AppError です。
// 共通の apperror に401の型が無いため、返す本Contextに定義します。
type UnauthorizedError struct {
	message string
}

// NewUnauthorizedError は生成時のメッセージを持つ UnauthorizedError を返します。
func NewUnauthorizedError(message string) *UnauthorizedError {
	return &UnauthorizedError{message: message}
}

// Error は生成時に渡したメッセージを返します。
func (e *UnauthorizedError) Error() string { return e.message }

// StatusCode は401を返します。
func (e *UnauthorizedError) StatusCode() int { return http.StatusUnauthorized }

// LogLevel は slog.LevelInfo を返します。
func (e *UnauthorizedError) LogLevel() slog.Level { return slog.LevelInfo }
