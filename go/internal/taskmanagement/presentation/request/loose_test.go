package request_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/request"
)

func decode[T any](t *testing.T, raw string) T {
	t.Helper()

	var v T
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		t.Fatalf("Unmarshal(%s) error = %v", raw, err)
	}

	return v
}

func show[T any](p *T) any {
	if p == nil {
		return nil
	}

	return *p
}

func TestLooseString(t *testing.T) {
	tests := []struct {
		json string
		want any
	}{
		{`"目標"`, "目標"}, {`""`, ""}, {`3`, "3"}, {`-0`, "0"},
		{`12345678901234567890`, "12345678901234567890"},
		{`1.5`, "1.5"}, {`-0.0`, "-0.0"}, {`100.0`, "100.0"}, {`1e3`, "1000.0"},
		{`0.0001`, "0.0001"}, {`0.00001`, "1.0e-05"}, {`1e15`, "1.0e+15"},
		{`1.5e300`, "1.5e+300"}, {`1e400`, "Infinity"}, {`-1e400`, "-Infinity"},
		{`true`, "t"}, {`false`, "f"}, {`null`, nil}, {`{"a":1}`, nil}, {`[1]`, nil},
	}

	for _, tt := range tests {
		got := decode[request.LooseString](t, tt.json)
		if show(got.Ptr()) != tt.want {
			t.Errorf("%s: Ptr() = %v, want %v", tt.json, show(got.Ptr()), tt.want)
		}
	}
}

func TestLooseUint(t *testing.T) {
	tests := []struct {
		json string
		want any
	}{
		{`3`, uint(3)}, {`"3"`, uint(3)}, {`"1abc"`, uint(1)}, {`"abc"`, uint(0)},
		{`1.9`, uint(1)}, {`-1`, uint(0)}, {`1e400`, uint(0)}, {`true`, uint(1)},
		{`false`, uint(0)}, {`""`, nil}, {`"  "`, nil}, {`null`, nil}, {`{}`, nil},
		{`[1]`, nil},
	}

	for _, tt := range tests {
		got := decode[request.LooseUint](t, tt.json)
		if show(got.Ptr()) != tt.want {
			t.Errorf("%s: Ptr() = %v, want %v", tt.json, show(got.Ptr()), tt.want)
		}
	}
}

func TestLooseUintList(t *testing.T) {
	tests := []struct {
		name     string
		json     string
		ids      []uint
		provided bool
		invalid  bool
	}{
		{name: "数値と数値の文字列", json: `[1,"2",3.9]`, ids: []uint{1, 2, 3}, provided: true},
		{name: "重複は残す", json: `[1,1]`, ids: []uint{1, 1}, provided: true},
		{name: "空配列", json: `[]`, provided: true},
		{name: "空の要素を除く", json: `["",null,false," ",4]`, ids: []uint{4}, provided: true},
		{name: "数値にできない文字列", json: `["abc",2]`, ids: []uint{2}, provided: true,
			invalid: true},
		{name: "数字の後に文字", json: `["1abc"]`, provided: true, invalid: true},
		{name: "負の数値", json: `[-1]`, provided: true, invalid: true},
		{name: "真偽値true", json: `[true]`, provided: true, invalid: true},
		{name: "文字列", json: `"1"`},
		{name: "数値", json: `1`},
		{name: "null", json: `null`},
		{name: "オブジェクトの要素", json: `[1,{}]`},
		{name: "配列の要素", json: `[[1]]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := decode[request.LooseUintList](t, tt.json)
			if !slices.Equal(got.IDs(), tt.ids) || got.Provided() != tt.provided ||
				got.Invalid() != tt.invalid {
				t.Errorf("IDs() = %v, Provided() = %v, Invalid() = %v, want %v, %v, %v",
					got.IDs(), got.Provided(), got.Invalid(), tt.ids, tt.provided, tt.invalid)
			}
		})
	}

	t.Run("キーの有無をポインタで区別する", func(t *testing.T) {
		type body struct {
			IDs *request.LooseUintList `json:"ids"`
		}
		for raw, want := range map[string]bool{`{}`: false, `{"ids":null}`: false,
			`{"ids":[]}`: true} {
			if got := decode[body](t, raw).IDs != nil; got != want {
				t.Errorf("%s: ポインタが非nil = %v, want %v", raw, got, want)
			}
		}
	})
}
