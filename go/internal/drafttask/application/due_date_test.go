package application_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
)

func TestNewDueDate(t *testing.T) {
	for _, tt := range []struct {
		raw     string
		want    string
		wantErr error
	}{
		{raw: "2026-01-02", want: "2026/01/02"},
		{raw: "2026/1/2", want: "2026/01/02"},
		{raw: "2026.1.2", want: "2026/01/02"},
		{raw: "20260102", want: "2026/01/02"},
		{raw: " 2026-01-02 ", want: "2026/01/02"},
		// 時刻と時刻帯は使わず、日付の部分をそのまま使う
		{raw: "2026-01-01T15:00:00.000Z", want: "2026/01/01"},
		{raw: "2026-01-01 23:59+09:00", want: "2026/01/01"},
		{raw: ""},
		{raw: " \t　"},
		{raw: "Jan 2", wantErr: application.ErrInvalidDueDate},
		{raw: "2026-02-30", wantErr: application.ErrInvalidDueDate},
		{raw: "2026-1/2", wantErr: application.ErrInvalidDueDate},
		{raw: "0000-01-01", wantErr: application.ErrInvalidDueDate},
	} {
		got, err := application.NewDueDate(tt.raw)
		if !errors.Is(err, tt.wantErr) {
			t.Errorf("NewDueDate(%q) error = %v, want %v", tt.raw, err, tt.wantErr)

			continue
		}
		if got.String() != tt.want || got.IsZero() != (tt.want == "") {
			t.Errorf("NewDueDate(%q) = %q（IsZero=%v）, want %q",
				tt.raw, got.String(), got.IsZero(), tt.want)
		}
	}
}

func TestDueDate_String(t *testing.T) {
	due, err := application.NewDueDate("2026-3-4")
	if err != nil {
		t.Fatalf("NewDueDate() error = %v", err)
	}
	if got := due.String(); got != "2026/03/04" {
		t.Errorf("String() = %q, want 2026/03/04", got)
	}
	if got := (application.DueDate{}).String(); got != "" {
		t.Errorf("未設定の String() = %q, want 空文字列", got)
	}
}

func TestDueDate_ScanValue(t *testing.T) {
	var due application.DueDate
	if err := due.Scan(time.Date(2026, 1, 2, 0, 0, 0, 0, time.Local)); err != nil {
		t.Fatalf("Scan() error = %v", err)
	}
	value, err := due.Value()
	if err != nil || value != "2026-01-02" {
		t.Errorf("Value() = %v, %v, want 2026-01-02", value, err)
	}

	if err = due.Scan(nil); err != nil || !due.IsZero() {
		t.Errorf("Scan(nil) = %v, IsZero = %v, want 未設定", err, due.IsZero())
	}
	if value, err = due.Value(); err != nil || value != nil {
		t.Errorf("未設定の Value() = %v, %v, want nil", value, err)
	}

	if err = due.Scan("2026-01-02"); err == nil {
		t.Error("Scan(文字列) error = nil, want error")
	}
}
