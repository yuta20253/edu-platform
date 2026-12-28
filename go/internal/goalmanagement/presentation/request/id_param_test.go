package request_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/request"
)

func TestParseID(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want uint
	}{
		{name: "数字のみは、その値になる", raw: "12", want: 12},
		{name: "数字の後ろの文字は無視される", raw: "12abc", want: 12},
		{name: "先頭の空白を読み飛ばす", raw: " \t7", want: 7},
		{name: "+符号を許す", raw: "+5", want: 5},
		{name: "数字の間の1つの_は区切りとして読み飛ばす", raw: "1_000", want: 1000},
		{name: "数字の間の連続した_は、手前までを値とする", raw: "1__0", want: 1},
		{name: "空文字は0", raw: "", want: 0},
		{name: "数字に至らない文字列は0", raw: "abc", want: 0},
		{name: "負の値は0", raw: "-1", want: 0},
		{name: "全角数字は0", raw: "１２", want: 0},
		{name: "uintで表せない桁数は0", raw: "18446744073709551616", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := request.ParseID(tt.raw); got != tt.want {
				t.Errorf("ParseID(%q) = %d, want %d", tt.raw, got, tt.want)
			}
		})
	}
}
