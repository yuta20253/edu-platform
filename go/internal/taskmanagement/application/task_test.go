package application_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func validTask(t *testing.T) application.Task {
	t.Helper()

	return application.Task{
		Title: "タイトル", Content: "内容", Priority: application.PriorityNormal,
		DueDate: newDueDate(t, "2026-12-27"),
	}
}

// requireErrors は、err が want のエラーだけをすべて含むことを確かめます。
func requireErrors(t *testing.T, err error, want ...error) {
	t.Helper()

	var got []error
	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		got = joined.Unwrap()
	}
	if !slices.Equal(got, want) {
		t.Errorf("Validate() = %v, want %v", got, want)
	}
}

func TestTask_Validate(t *testing.T) {
	t.Run("タイトルと内容が空", func(t *testing.T) {
		task := validTask(t)
		task.Title, task.Content = " 　", ""
		requireErrors(t, task.Validate(),
			application.ErrTitleRequired, application.ErrContentRequired)
	})

	t.Run("長いタイトル", func(t *testing.T) {
		task := validTask(t)
		task.Title = strings.Repeat("あ", 100)
		if err := task.Validate(); err != nil {
			t.Errorf("100文字の Validate() = %v, want nil", err)
		}
		task.Title += "あ"
		requireErrors(t, task.Validate(), application.ErrTitleTooLong)
	})

	t.Run("期限が未設定", func(t *testing.T) {
		task := validTask(t)
		task.DueDate = application.DueDate{}
		requireErrors(t, task.Validate(), application.ErrDueDateRequired)
	})

	t.Run("複数のエラー", func(t *testing.T) {
		task := application.Task{Content: "内容", Status: application.TaskStatus(9)}
		err := task.Validate()
		for _, want := range []error{
			application.ErrTitleRequired, application.ErrDueDateRequired,
			application.ErrPriorityRequired, application.ErrInvalidTaskStatus,
		} {
			if !errors.Is(err, want) {
				t.Errorf("Validate() = %v に %v がありません", err, want)
			}
		}
	})

	t.Run("すべて妥当", func(t *testing.T) {
		task := validTask(t)
		if err := task.Validate(); err != nil {
			t.Errorf("Validate() = %v, want nil", err)
		}
	})
}

func TestTask_ApplyStatus(t *testing.T) {
	t.Run("完了", func(t *testing.T) {
		task := validTask(t)
		before := time.Now().UTC()
		task.ApplyStatus(application.TaskStatusCompleted)

		if task.Status != application.TaskStatusCompleted || task.CompletedAt == nil ||
			task.CompletedAt.Before(before) || task.CompletedAt.After(time.Now().UTC()) {
			t.Errorf("Status = %v, CompletedAt = %v", task.Status, task.CompletedAt)
		}
	})

	t.Run("完了以外", func(t *testing.T) {
		for _, status := range []application.TaskStatus{
			application.TaskStatusNotStarted, application.TaskStatusInProgress,
		} {
			now := time.Now()
			task := validTask(t)
			task.CompletedAt = &now
			task.ApplyStatus(status)

			if task.Status != status || task.CompletedAt != nil {
				t.Errorf("Status = %v, CompletedAt = %v", task.Status, task.CompletedAt)
			}
		}
	})
}

func TestTask_IsNotStarted(t *testing.T) {
	for status, want := range map[application.TaskStatus]bool{
		application.TaskStatusNotStarted: true,
		application.TaskStatusInProgress: false,
		application.TaskStatusCompleted:  false,
	} {
		if got := (application.Task{Status: status}).IsNotStarted(); got != want {
			t.Errorf("IsNotStarted(%v) = %v, want %v", status, got, want)
		}
	}
}
