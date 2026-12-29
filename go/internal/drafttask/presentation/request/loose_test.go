package request_test

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/request"
)

// readLoose は、{"v": value} を読みます。value が空の場合はキーを持たせません。
func readLoose[T any](t *testing.T, value string) T {
	t.Helper()

	body := `{}`
	if value != "" {
		body = `{"v":` + value + `}`
	}
	var got struct {
		V T `json:"v"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("Unmarshal(%s) error = %v", body, err)
	}

	return got.V
}

func TestLooseInt(t *testing.T) {
	value := func(n int) *int { return &n }

	for raw, want := range map[string]*int{
		"":                       nil,
		`null`:                   nil,
		`""`:                     nil,
		`" \t　"`:                 nil,
		`{}`:                     nil,
		`[1]`:                    nil,
		`true`:                   value(1),
		`false`:                  value(0),
		`3`:                      value(3),
		`-3`:                     value(-3),
		`3.7`:                    value(3),
		`-3.7`:                   value(-3),
		`1e1`:                    value(10),
		`"3"`:                    value(3),
		`" +3"`:                  value(3),
		`"-3"`:                   value(-3),
		`"3abc"`:                 value(3),
		`"3.7"`:                  value(3),
		`"1_000"`:                value(1000),
		`"normal"`:               value(0),
		`"　3"`:                   value(0),
		`99999999999999999999`:   value(math.MaxInt),
		`-99999999999999999999`:  value(math.MinInt),
		`1e400`:                  value(math.MaxInt),
		`-1e400`:                 value(math.MinInt),
		`"99999999999999999999"`: value(math.MaxInt),
	} {
		got := readLoose[request.LooseInt](t, raw).Ptr()
		if (got == nil) != (want == nil) || got != nil && *got != *want {
			t.Errorf("%q = %v, want %v", raw, deref(got), deref(want))
		}
	}
}

func TestLooseString(t *testing.T) {
	value := func(s string) *string { return &s }

	for raw, want := range map[string]*string{
		"":       nil,
		`null`:   nil,
		`{}`:     nil,
		`[]`:     nil,
		`""`:     value(""),
		`"文字列"`:  value("文字列"),
		`true`:   value("t"),
		`false`:  value("f"),
		`10`:     value("10"),
		`-0`:     value("0"),
		`1.50`:   value("1.5"),
		`100.0`:  value("100.0"),
		`1e15`:   value("1.0e+15"),
		`1.5e-5`: value("1.5e-05"),
		`1e400`:  value("Infinity"),
		`-1e400`: value("-Infinity"),
	} {
		got := readLoose[request.LooseString](t, raw).Ptr()
		if (got == nil) != (want == nil) || got != nil && *got != *want {
			t.Errorf("%q = %v, want %v", raw, deref(got), deref(want))
		}
	}
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}

	return *p
}
