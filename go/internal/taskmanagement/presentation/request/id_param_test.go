package request_test

import (
	"math"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/request"
)

func TestParseID(t *testing.T) {
	for raw, want := range map[string]uint{
		"1": 1, " 12": 12, "+3": 3, "1abc": 1, "1_000": 1000, "1__0": 1, "1_": 1,
		"-1": 0, "abc": 0, "": 0, "99999999999999999999": 0,
	} {
		if got := request.ParseID(raw); got != want {
			t.Errorf("ParseID(%q) = %d, want %d", raw, got, want)
		}
	}
}

func TestParseCount(t *testing.T) {
	for raw, want := range map[string]int{
		"1": 1, " +12": 12, "5abc": 5, "0": 0, "-1": 0, "abc": 0, "": 0,
		"99999999999999999999": math.MaxInt,
	} {
		if got := request.ParseCount(raw); got != want {
			t.Errorf("ParseCount(%q) = %d, want %d", raw, got, want)
		}
	}
}
