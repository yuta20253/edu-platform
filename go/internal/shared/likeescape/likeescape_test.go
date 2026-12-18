package likeescape_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/likeescape"
)

func TestEscape(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "パーセントの直前に!が付く", input: "50%", want: "50!%"},
		{name: "アンダースコアの直前に!が付く", input: "a_b", want: "a!_b"},
		{name: "!の直前に!が付く", input: "a!b", want: "a!!b"},
		{name: "バックスラッシュはそのまま", input: `a\b`, want: `a\b`},
		{name: "3種類が混在しても二重にエスケープしない", input: "!%_", want: "!!!%!_"},
		{name: "エスケープ対象を含まない文字列はそのまま", input: "札幌市", want: "札幌市"},
		{name: "空文字は空文字", input: "", want: ""},
		{name: "前後にパーセントを付けない", input: "abc", want: "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := likeescape.Escape(tt.input)
			if got != tt.want {
				t.Errorf("Escape(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
