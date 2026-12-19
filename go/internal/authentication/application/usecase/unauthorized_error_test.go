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
	t.Run("401・Infoレベル・生成時のメッセージ", func(t *testing.T) {
		err := usecase.NewUnauthorizedError("認証に失敗しました")

		if got := err.StatusCode(); got != http.StatusUnauthorized {
			t.Errorf("StatusCode() = %d, want %d", got, http.StatusUnauthorized)
		}
		if got := err.LogLevel(); got != slog.LevelInfo {
			t.Errorf("LogLevel() = %v, want %v", got, slog.LevelInfo)
		}
		if got := err.Error(); got != "認証に失敗しました" {
			t.Errorf("Error() = %q, want %q", got, "認証に失敗しました")
		}
	})

	t.Run("errors.AsでAppErrorとして取り出せる", func(t *testing.T) {
		var err error = usecase.NewUnauthorizedError("認証に失敗しました")

		var appErr apperror.AppError
		if !errors.As(err, &appErr) {
			t.Fatal("errors.As() = false, want true")
		}
		if appErr.StatusCode() != http.StatusUnauthorized {
			t.Errorf("StatusCode() = %d, want %d", appErr.StatusCode(), http.StatusUnauthorized)
		}
	})
}
