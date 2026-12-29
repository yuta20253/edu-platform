package application_test

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestValidationError(t *testing.T) {
	tests := []struct {
		name     string
		err      apperror.AppError
		status   int
		messages []string
	}{
		{
			name: "複数のメッセージの422",
			err: application.NewValidationError([]error{
				application.ErrTitleRequired, application.ErrContentRequired,
			}),
			status:   http.StatusUnprocessableEntity,
			messages: []string{"タイトルを入力してください", "内容を入力してください"},
		},
		{
			name:     "400",
			err:      application.NewBadRequestError("形式が正しくありません"),
			status:   http.StatusBadRequest,
			messages: []string{"形式が正しくありません"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.err.StatusCode() != tt.status || tt.err.LogLevel() != slog.LevelInfo {
				t.Errorf("StatusCode() = %d, LogLevel() = %v, want %d, INFO",
					tt.err.StatusCode(), tt.err.LogLevel(), tt.status)
			}

			var messages apperror.Messages
			if !errors.As(tt.err, &messages) {
				t.Fatal("apperror.Messages を実装していません")
			}
			if got := messages.Messages(); !slices.Equal(got, tt.messages) {
				t.Errorf("Messages() = %v, want %v", got, tt.messages)
			}
			if tt.err.Error() == "" {
				t.Error("Error() が空です")
			}
		})
	}

	err := application.NewValidationError([]error{application.ErrUnitNotFound})
	if !errors.Is(err, application.ErrUnitNotFound) {
		t.Error("errors.Is で内包するエラーを判別できません")
	}
}
