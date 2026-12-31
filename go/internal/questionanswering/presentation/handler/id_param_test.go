package handler

import "testing"

func TestParseID(t *testing.T) {
	t.Run("先頭の空白と符号を読み飛ばして続く数字を読み、読めない値は0にする", func(t *testing.T) {
		for raw, want := range map[string]uint{
			"1": 1, " 12": 12, "+3": 3, "1abc": 1, "1_000": 1000, "1__0": 1, "1_": 1,
			"-1": 0, "abc": 0, "": 0, "99999999999999999999": 0,
		} {
			if got := parseID(raw); got != want {
				t.Errorf("parseID(%q) = %d, want %d", raw, got, want)
			}
		}
	})
}
