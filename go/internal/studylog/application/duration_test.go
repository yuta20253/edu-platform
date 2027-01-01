package application_test

import (
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
)

func TestNewDuration(t *testing.T) {
	startedAt := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name    string
		elapsed time.Duration
		want    int
	}{
		{name: "経過が無ければ0", elapsed: 0, want: 0},
		{name: "1分未満は0", elapsed: 30 * time.Second, want: 0},
		{name: "59秒は0", elapsed: 59 * time.Second, want: 0},
		{name: "60秒は1", elapsed: 60 * time.Second, want: 1},
		{name: "119秒は1", elapsed: 119 * time.Second, want: 1},
		{name: "分単位で切り捨てる", elapsed: 90*time.Minute + 59*time.Second, want: 90},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := application.NewDuration(startedAt, startedAt.Add(tt.elapsed))

			if got.Minutes() != tt.want {
				t.Errorf("NewDuration().Minutes() = %d, want %d", got.Minutes(), tt.want)
			}
		})
	}
}
