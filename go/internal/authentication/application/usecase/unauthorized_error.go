// Package usecase は authentication Context のUseCaseと、複数のUseCaseが使う共通のApplication要素を定義します。
package usecase

import (
	"log/slog"
	"net/http"
)

// UnauthorizedError は、401を返すエラーを表す AppError です。
// Rails現行が422以外（401）を返すエラーのため、共通の apperror ではなく、返す本Contextに定義します。
type UnauthorizedError struct {
	message string
}

// NewUnauthorizedError は、生成時のメッセージを持つ UnauthorizedError を返します。
func NewUnauthorizedError(message string) *UnauthorizedError {
	return &UnauthorizedError{message: message}
}

// Error は、生成時に渡したメッセージを返します。
func (e *UnauthorizedError) Error() string { return e.message }

// StatusCode は、401を返します。
func (e *UnauthorizedError) StatusCode() int { return http.StatusUnauthorized }

// LogLevel は、slog.LevelInfo を返します。
func (e *UnauthorizedError) LogLevel() slog.Level { return slog.LevelInfo }
