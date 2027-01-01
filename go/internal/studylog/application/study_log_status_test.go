package application_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
)

func TestStudyLogStatus_String(t *testing.T) {
	// 値は study_logs.status の整数と一致させる
	tests := []struct {
		name   string
		status application.StudyLogStatus
		value  int
		want   string
	}{
		{name: "学習中", status: application.StudyLogStatusStudying, value: 0, want: "studying"},
		{name: "完了", status: application.StudyLogStatusCompleted, value: 1, want: "completed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if int(tt.status) != tt.value {
				t.Errorf("値 = %d, want %d", int(tt.status), tt.value)
			}
			if got := tt.status.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStudyLogStatus_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		status application.StudyLogStatus
		want   bool
	}{
		{name: "学習中", status: 0, want: true},
		{name: "完了", status: 1, want: true},
		{name: "2は範囲外", status: 2, want: false},
		{name: "負の値は範囲外", status: -1, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.status.IsValid(); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}
