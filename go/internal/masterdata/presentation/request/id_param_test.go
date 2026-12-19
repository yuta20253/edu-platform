package request

import "testing"

func TestParseID(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want uint
	}{
		{name: "数字のみは、その値になる", raw: "12", want: 12},
		{name: "先頭の0は読み飛ばされる", raw: "007", want: 7},
		{name: "数字の後ろの文字は無視される", raw: "12abc", want: 12},
		{name: "小数点以下は無視される", raw: "1.5", want: 1},
		{name: "先頭の半角スペースを読み飛ばす", raw: " 7", want: 7},
		{name: "先頭のタブ・改行・垂直タブ・改ページ・復帰を読み飛ばす", raw: "\t\n\v\f\r9", want: 9},
		{name: "+符号を許す", raw: "+5", want: 5},
		{name: "数字の間の1つの_は区切りとして読み飛ばす", raw: "1_000", want: 1000},
		{name: "数字の間の連続した_は、手前までを値とする", raw: "1__0", want: 1},
		{name: "末尾の_は無視される", raw: "1_", want: 1},
		{name: "数字より前の_は区切りではなく0", raw: "_1", want: 0},
		{name: "符号の後ろの数字より前の_は0", raw: "+_1", want: 0},
		{name: "空文字は0", raw: "", want: 0},
		{name: "数字に至らない文字列は0", raw: "abc", want: 0},
		{name: "負の値は0", raw: "-1", want: 0},
		{name: "-0は0", raw: "-0", want: 0},
		{name: "+のみは0", raw: "+", want: 0},
		{name: "-のみは0", raw: "-", want: 0},
		{name: "符号の後ろに空白があると0", raw: "+ 5", want: 0},
		{name: "全角数字は0", raw: "１２", want: 0},
		{name: "全角空白で始まる値は0", raw: "　7", want: 0},
		{name: "NBSPで始まる値は0", raw: " 7", want: 0},
		{name: "空白のみは0", raw: "   ", want: 0},
		{name: "uintの最大値はそのまま解釈する", raw: "18446744073709551615", want: 18446744073709551615},
		{name: "uintで表せない桁数は0", raw: "18446744073709551616", want: 0},
		{name: "桁あふれする区切り付きの値は0", raw: "99999999999_99999999999", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseID(tt.raw); got != tt.want {
				t.Errorf("ParseID(%q) = %d, want %d", tt.raw, got, tt.want)
			}
		})
	}
}
