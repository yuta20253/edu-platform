package application_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestNewDueDate(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr error
	}{
		{name: "ハイフン区切り", raw: "2026-12-27", want: "2026/12/27"},
		{name: "スラッシュ区切り", raw: "2026/1/2", want: "2026/01/02"},
		{name: "ドット区切り", raw: "2026.12.27", want: "2026/12/27"},
		{name: "8桁", raw: "20261227", want: "2026/12/27"},
		{name: "時刻付き", raw: "2026-12-27T23:59:59+09:00", want: "2026/12/27"},
		{name: "空白区切りの時刻", raw: " 2026-12-27 10:00 ", want: "2026/12/27"},
		{name: "空文字は未設定", raw: ""},
		{name: "空白だけは未設定", raw: " 　 "},
		{name: "受け付けない形", raw: "12/27/2026", wantErr: application.ErrInvalidDueDate},
		{name: "区切りの混在", raw: "2026-12/27", wantErr: application.ErrInvalidDueDate},
		{name: "存在しない日付", raw: "2026-02-30", wantErr: application.ErrInvalidDueDate},
		{name: "年0", raw: "0000-01-01", wantErr: application.ErrInvalidDueDate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := application.NewDueDate(tt.raw)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NewDueDate(%q) error = %v, want %v", tt.raw, err, tt.wantErr)
			}
			if got.String() != tt.want || got.IsZero() != (tt.want == "") {
				t.Errorf("NewDueDate(%q) = %q（IsZero=%v）, want %q",
					tt.raw, got.String(), got.IsZero(), tt.want)
			}
		})
	}
}

func newDueDate(t *testing.T, raw string) application.DueDate {
	t.Helper()

	d, err := application.NewDueDate(raw)
	if err != nil {
		t.Fatalf("NewDueDate(%q) error = %v", raw, err)
	}

	return d
}

func TestDueDate_String(t *testing.T) {
	if got := newDueDate(t, "2026-01-02").String(); got != "2026/01/02" {
		t.Errorf("String() = %q, want 2026/01/02", got)
	}
	if got := (application.DueDate{}).String(); got != "" {
		t.Errorf("未設定の String() = %q, want 空", got)
	}
}

func TestDueDate_Compare(t *testing.T) {
	early, late := newDueDate(t, "2026-01-01"), newDueDate(t, "2026-01-02")
	var unset application.DueDate

	if !early.Before(late) || early.After(late) || !late.After(early) || early.After(early) {
		t.Error("前後の判定が正しくありません")
	}
	if unset.Before(late) || unset.After(late) || early.Before(unset) || early.After(unset) {
		t.Error("未設定との比較は偽です")
	}
}

func TestDueDate_ScanValue(t *testing.T) {
	var d application.DueDate
	if err := d.Scan(time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("Scan() error = %v", err)
	}
	if v, err := d.Value(); v != "2026-01-02" || err != nil {
		t.Errorf("Value() = %v, %v, want 2026-01-02", v, err)
	}
	if err := d.Scan(nil); err != nil || !d.IsZero() {
		t.Errorf("NULL の Scan() = %v（IsZero=%v）, want 未設定", err, d.IsZero())
	}
	if v, err := d.Value(); v != nil || err != nil {
		t.Errorf("未設定の Value() = %v, %v, want nil", v, err)
	}
	if err := d.Scan("2026-01-02"); err == nil {
		t.Error("文字列の Scan() error = nil, want error")
	}
}
