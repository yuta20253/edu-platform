package request

import (
	"log/slog"
	"net/http"
	"testing"
)

func TestPrefectureRequiredError(t *testing.T) {
	err := NewPrefectureRequiredError()

	t.Run("Errorは固定文言を返す", func(t *testing.T) {
		if got, want := err.Error(), "都道府県は必須です。"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	})

	t.Run("StatusCodeは400を返す", func(t *testing.T) {
		if got := err.StatusCode(); got != http.StatusBadRequest {
			t.Errorf("StatusCode() = %d, want %d", got, http.StatusBadRequest)
		}
	})

	t.Run("LogLevelはInfoを返す", func(t *testing.T) {
		if got := err.LogLevel(); got != slog.LevelInfo {
			t.Errorf("LogLevel() = %v, want %v", got, slog.LevelInfo)
		}
	})
}
