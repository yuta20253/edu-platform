package request_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/studylog/presentation/request"
)

func TestParseID(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want uint
	}{
		{name: "整数", raw: "12", want: 12},
		{name: "先頭の空白と+", raw: " +12", want: 12},
		{name: "後ろの文字は無視する", raw: "12abc", want: 12},
		{name: "数字の間の_は区切り", raw: "1_2", want: 12},
		{name: "連続する_で打ち切る", raw: "1__2", want: 1},
		{name: "数字でない", raw: "abc", want: 0},
		{name: "空", raw: "", want: 0},
		{name: "負の値", raw: "-1", want: 0},
		{name: "uintに収まらない", raw: "99999999999999999999", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := request.ParseID(tt.raw); got != tt.want {
				t.Errorf("ParseID(%q) = %d, want %d", tt.raw, got, tt.want)
			}
		})
	}
}
