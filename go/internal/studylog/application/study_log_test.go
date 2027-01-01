package application_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
)

func TestStudyLog_IsCompleted(t *testing.T) {
	tests := []struct {
		name   string
		status application.StudyLogStatus
		want   bool
	}{
		{name: "学習中", status: application.StudyLogStatusStudying, want: false},
		{name: "完了", status: application.StudyLogStatusCompleted, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := application.StudyLog{Status: tt.status}

			if got := log.IsCompleted(); got != tt.want {
				t.Errorf("IsCompleted() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStudyLog_Complete(t *testing.T) {
	startedAt := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	now := startedAt.Add(10*time.Minute + 30*time.Second)

	t.Run("終了時刻と所要時間と状態を設定する", func(t *testing.T) {
		log := application.StudyLog{
			Status: application.StudyLogStatusStudying, StartedAt: startedAt,
		}

		if err := log.Complete(now); err != nil {
			t.Fatalf("Complete() error = %v", err)
		}
		if log.EndedAt == nil || !log.EndedAt.Equal(now) {
			t.Errorf("EndedAt = %v, want %v", log.EndedAt, now)
		}
		if log.DurationMinutes == nil || *log.DurationMinutes != 10 {
			t.Errorf("DurationMinutes = %v, want 10", log.DurationMinutes)
		}
		if log.Status != application.StudyLogStatusCompleted {
			t.Errorf("Status = %v, want completed", log.Status)
		}
		if !log.StartedAt.Equal(startedAt) {
			t.Errorf("StartedAt = %v, want %v", log.StartedAt, startedAt)
		}
	})

	t.Run("完了済みは変更しない", func(t *testing.T) {
		endedAt := startedAt.Add(time.Minute)
		minutes := 1
		log := application.StudyLog{
			Status: application.StudyLogStatusCompleted, StartedAt: startedAt,
			EndedAt: &endedAt, DurationMinutes: &minutes,
		}
		before := log

		err := log.Complete(now)

		if !errors.Is(err, application.ErrAlreadyCompleted) {
			t.Fatalf("Complete() error = %v, want ErrAlreadyCompleted", err)
		}
		if log != before || !endedAt.Equal(startedAt.Add(time.Minute)) || minutes != 1 {
			t.Errorf("Complete() が値を変更しました: %+v", log)
		}
	})

	t.Run("範囲外の状態は変更しない", func(t *testing.T) {
		log := application.StudyLog{Status: 2, StartedAt: startedAt}
		before := log

		err := log.Complete(now)

		if !errors.Is(err, application.ErrInvalidStudyLogStatus) {
			t.Fatalf("Complete() error = %v, want ErrInvalidStudyLogStatus", err)
		}
		if log != before {
			t.Errorf("Complete() が値を変更しました: %+v", log)
		}
	})
}
