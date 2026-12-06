package usecase_test

import (
	"errors"
	"log/slog"
	"net/http"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

func TestUnauthorizedError(t *testing.T) {
	var err error = usecase.NewUnauthorizedError("認証に失敗しました")

	tests := []struct {
		name string
		got  func() any
		want any
	}{
		{name: "Error()が生成時のメッセージを返す", got: func() any { return err.Error() },
			want: "認証に失敗しました"},
		{name: "StatusCode()が401を返す", got: func() any {
			var appErr apperror.AppError
			errors.As(err, &appErr)

			return appErr.StatusCode()
		}, want: http.StatusUnauthorized},
		{name: "LogLevel()がslog.LevelInfoを返す", got: func() any {
			var appErr apperror.AppError
			errors.As(err, &appErr)

			return appErr.LogLevel()
		}, want: slog.LevelInfo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.got(); got != tt.want {
				t.Errorf("got = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("errors.Asでapperror.AppErrorとして取り出せる", func(t *testing.T) {
		var appErr apperror.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("errors.As() = false, want true")
		}
	})
}
