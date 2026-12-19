// Package usecase は authentication Context のUseCaseと、複数のUseCaseが使う共通のApplication要素を定義します。
package usecase

import "log/slog"

// UnauthorizedError は、401を返すエラーを表す AppError です。
type UnauthorizedError struct {
	message string
}

// NewUnauthorizedError は、生成時のメッセージを持つ UnauthorizedError を返します。
func NewUnauthorizedError(message string) *UnauthorizedError {
	return &UnauthorizedError{message: message}
}

// Error はメッセージを返します。
func (e *UnauthorizedError) Error() string { return "" }

// StatusCode はHTTPステータスを返します。
func (e *UnauthorizedError) StatusCode() int { return 0 }

// LogLevel はログレベルを返します。
func (e *UnauthorizedError) LogLevel() slog.Level { return slog.LevelError }
