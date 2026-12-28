package application_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestTaskStatus_String(t *testing.T) {
	tests := []struct {
		name   string
		status application.TaskStatus
		want   string
	}{
		{name: "未着手", status: application.TaskStatusNotStarted, want: "not_started"},
		{name: "進行中", status: application.TaskStatusInProgress, want: "in_progress"},
		{name: "完了", status: application.TaskStatusCompleted, want: "completed"},
		{name: "範囲外は空文字列", status: application.TaskStatus(3), want: ""},
		{name: "負の値は空文字列", status: application.TaskStatus(-1), want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTaskStatus_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		status application.TaskStatus
		want   bool
	}{
		{name: "未着手", status: 0, want: true},
		{name: "進行中", status: 1, want: true},
		{name: "完了", status: 2, want: true},
		{name: "範囲外", status: 3, want: false},
		{name: "負の値", status: -1, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseTaskStatus(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    application.TaskStatus
		wantErr error
	}{
		{name: "未着手", raw: "not_started", want: application.TaskStatusNotStarted},
		{name: "進行中", raw: "in_progress", want: application.TaskStatusInProgress},
		{name: "完了", raw: "completed", want: application.TaskStatusCompleted},
		{name: "未知の文字列", raw: "done", wantErr: application.ErrInvalidTaskStatus},
		{name: "数値", raw: "1", wantErr: application.ErrInvalidTaskStatus},
		{name: "空", raw: "", wantErr: application.ErrInvalidTaskStatus},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := application.ParseTaskStatus(tt.raw)
			if got != tt.want || !errors.Is(err, tt.wantErr) {
				t.Errorf("ParseTaskStatus(%q) = %v, %v, want %v, %v",
					tt.raw, got, err, tt.want, tt.wantErr)
			}
		})
	}
}
