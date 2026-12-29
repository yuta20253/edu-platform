package request_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/request"
)

func TestParseID(t *testing.T) {
	for raw, want := range map[string]uint{
		"12":                   12,
		" 12":                  12,
		"+12":                  12,
		"12abc":                12,
		"1_000":                1000,
		"1__0":                 1,
		"abc":                  0,
		"":                     0,
		"-1":                   0,
		"99999999999999999999": 0,
	} {
		if got := request.ParseID(raw); got != want {
			t.Errorf("ParseID(%q) = %d, want %d", raw, got, want)
		}
	}
}
