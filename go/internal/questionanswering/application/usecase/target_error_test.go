package usecase

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

func TestToAppError(t *testing.T) {
	t.Run("タスクと単元が無いエラーは404になる", func(t *testing.T) {
		for target, message := range map[error]string{
			domain.ErrTaskNotFound: "タスクが見つかりません",
			domain.ErrUnitNotFound: "単元が見つかりません",
		} {
			err := toAppError(fmt.Errorf("確認に失敗しました: %w", target))

			var appErr apperror.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("toAppError() = %v, want AppError", err)
			}
			if appErr.StatusCode() != http.StatusNotFound || appErr.Error() != message ||
				appErr.LogLevel() != slog.LevelInfo {
				t.Errorf("toAppError() = %d %q %v", appErr.StatusCode(), appErr.Error(),
					appErr.LogLevel())
			}
			if !errors.Is(err, target) {
				t.Errorf("errors.Is(%v) = false", target)
			}
		}
	})

	t.Run("それ以外はそのまま返す", func(t *testing.T) {
		cause := errors.New("接続に失敗しました")

		// errors.Is ではなく、同じ値が返ることを確かめる
		if got := toAppError(cause); got != cause {
			t.Errorf("toAppError() = %v, want %v", got, cause)
		}
	})
}
