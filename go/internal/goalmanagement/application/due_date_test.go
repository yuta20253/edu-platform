package application_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
)

func mustDueDate(t *testing.T, raw string) application.DueDate {
	t.Helper()

	d, err := application.NewDueDate(raw)
	if err != nil {
		t.Fatalf("NewDueDate(%q) error = %v", raw, err)
	}

	return d
}

func TestNewDueDate(t *testing.T) {
	t.Run("受け付ける形", assertNewDueDateAccepts)
	t.Run("受け付けない形", assertNewDueDateRejects)
	t.Run("空白だけは未入力", assertNewDueDateBlank)
	t.Run("年0は受け付けない", assertNewDueDateRejectsYearZero)
	t.Run("年1は受け付ける", func(t *testing.T) {
		if got := mustDueDate(t, "0001-01-01").String(); got != "0001/01/01" {
			t.Errorf("String() = %q, want 0001/01/01", got)
		}
	})
}

func assertNewDueDateAccepts(t *testing.T) {
	tests := []struct{ raw, want string }{
		{"2026-12-27", "2026/12/27"},
		{"2026/1/5", "2026/01/05"},
		{"2026.12.27", "2026/12/27"},
		{"20261227", "2026/12/27"},
		{"2026-12-27T10:00:00+09:00", "2026/12/27"},
		{"2026-12-27T23:59", "2026/12/27"},
		{"2026-12-27 10:00:00.123Z", "2026/12/27"},
		{"20261227 9:00-05:00", "2026/12/27"},
		{"  2026-12-27\n", "2026/12/27"},
		{"　2026-12-27　", "2026/12/27"},
		{"2028-02-29", "2028/02/29"},
	}

	for _, tt := range tests {
		got, err := application.NewDueDate(tt.raw)
		if err != nil || got.String() != tt.want {
			t.Errorf("NewDueDate(%q) = %q, %v, want %q", tt.raw, got.String(), err, tt.want)
		}
	}
}

func assertNewDueDateRejects(t *testing.T) {
	for _, raw := range []string{
		"12/27", "27", "Monday", "abc2026-12-27", "2026-12-27abc", "t",
		"2026-02-30", "2026-02-29", "2026-13-01", "2026-12-00", "20261301",
		"2026-12/27", "2026 12 27", "26-12-27", "202612270", "2026127",
		"2026-12-27T", "2026-12-27T10", "2026-12-27 abc", "2026-12-27T10:00+0900",
		"R8.12.27", "２０２６-12-27",
	} {
		got, err := application.NewDueDate(raw)
		if !errors.Is(err, application.ErrInvalidDueDate) {
			t.Errorf("NewDueDate(%q) error = %v, want ErrInvalidDueDate", raw, err)
		}
		if !got.IsZero() {
			t.Errorf("NewDueDate(%q) = %q, want 未設定", raw, got.String())
		}
	}
}

func assertNewDueDateBlank(t *testing.T) {
	for _, raw := range []string{"", " ", "\t\n", "　", " 　 "} {
		got, err := application.NewDueDate(raw)
		if err != nil || !got.IsZero() {
			t.Errorf("NewDueDate(%q) = %q, %v, want 未設定, nil", raw, got.String(), err)
		}
	}
}

func assertNewDueDateRejectsYearZero(t *testing.T) {
	for _, raw := range []string{
		"0000-01-01", "0000/1/1", "0000.12.31", "00000101", "0000-01-01T10:00:00Z",
	} {
		got, err := application.NewDueDate(raw)
		if !errors.Is(err, application.ErrInvalidDueDate) || !got.IsZero() {
			t.Errorf("NewDueDate(%q) = %q, %v, want ErrInvalidDueDate", raw, got.String(), err)
		}
	}
}

func TestDueDate_String(t *testing.T) {
	t.Run("日付あり", func(t *testing.T) {
		if got := mustDueDate(t, "2026-01-05").String(); got != "2026/01/05" {
			t.Errorf("String() = %q, want 2026/01/05", got)
		}
	})

	t.Run("未設定", func(t *testing.T) {
		if got := (application.DueDate{}).String(); got != "" {
			t.Errorf("String() = %q, want 空文字列", got)
		}
	})
}

func TestDueDate_IsZero(t *testing.T) {
	if !(application.DueDate{}).IsZero() {
		t.Error("未設定の IsZero() = false, want true")
	}
	if mustDueDate(t, "2026-12-27").IsZero() {
		t.Error("日付ありの IsZero() = true, want false")
	}
}

func TestDueDate_Ptr(t *testing.T) {
	if got := (application.DueDate{}).Ptr(); got != nil {
		t.Errorf("未設定の Ptr() = %v, want nil", got)
	}

	d := mustDueDate(t, "2026-12-27")
	got := d.Ptr()
	want := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	if got == nil || !got.Equal(want) {
		t.Fatalf("Ptr() = %v, want %v", got, want)
	}

	*got = got.AddDate(1, 0, 0)
	if d.String() != "2026/12/27" {
		t.Errorf("Ptr() の書き換えが元の値に及んでいます: %s", d.String())
	}
}

func TestDueDate_BeforeAfter(t *testing.T) {
	early, late := mustDueDate(t, "2026-12-26"), mustDueDate(t, "2026-12-27")
	unset := application.DueDate{}

	tests := []struct {
		name          string
		a, b          application.DueDate
		before, after bool
	}{
		{name: "前の日", a: early, b: late, before: true},
		{name: "後の日", a: late, b: early, after: true},
		{name: "同じ日", a: late, b: late},
		{name: "左が未設定", a: unset, b: late},
		{name: "右が未設定", a: late, b: unset},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Before(tt.b); got != tt.before {
				t.Errorf("Before() = %v, want %v", got, tt.before)
			}
			if got := tt.a.After(tt.b); got != tt.after {
				t.Errorf("After() = %v, want %v", got, tt.after)
			}
		})
	}
}

func TestDueDate_ScanValue(t *testing.T) {
	var d application.DueDate
	jst := time.FixedZone("Asia/Tokyo", 9*60*60)
	if err := d.Scan(time.Date(2026, 12, 27, 0, 0, 0, 0, jst)); err != nil {
		t.Fatalf("Scan() error = %v", err)
	}
	value, err := d.Value()
	want := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	if got, ok := value.(time.Time); err != nil || !ok || !got.Equal(want) {
		t.Errorf("Value() = %v, %v, want %v", value, err, want)
	}

	if err = d.Scan(nil); err != nil || !d.IsZero() {
		t.Errorf("Scan(nil) = %v, IsZero() = %v, want nil, true", err, d.IsZero())
	}
	if value, err = d.Value(); err != nil || value != nil {
		t.Errorf("未設定の Value() = %v, %v, want nil, nil", value, err)
	}

	if err = d.Scan("2026-12-27"); err == nil {
		t.Error("Scan(string) error = nil, want error")
	}
}
