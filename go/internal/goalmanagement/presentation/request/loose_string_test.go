package request_test

import (
	"encoding/json"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/request"
)

func TestLooseString_UnmarshalJSON(t *testing.T) {
	str := func(s string) *string { return &s }
	tests := []struct {
		name string
		json string
		want *string
	}{
		{name: "文字列はそのまま", json: `"目標"`, want: str("目標")},
		{name: "エスケープを解く", json: `"a\nb\u3042"`, want: str("a\nbあ")},
		{name: "空文字は空文字のまま", json: `""`, want: str("")},
		{name: "整数", json: `123`, want: str("123")},
		{name: "負の整数", json: `-5`, want: str("-5")},
		{name: "-0", json: `-0`, want: str("0")},
		{name: "int64に入らない整数", json: `12345678901234567890`, want: str("12345678901234567890")},
		{name: "小数", json: `1.5`, want: str("1.5")},
		{name: "負の小数", json: `-1.5`, want: str("-1.5")},
		{name: "ゼロの小数", json: `0.0`, want: str("0.0")},
		{name: "負のゼロの小数", json: `-0.0`, want: str("-0.0")},
		{name: "整数値の小数", json: `100.0`, want: str("100.0")},
		{name: "指数表記", json: `1e3`, want: str("1000.0")},
		{name: "固定表記で出せる最小", json: `0.0001`, want: str("0.0001")},
		{name: "指数表記になる小さい値", json: `0.00001`, want: str("1.0e-05")},
		{name: "固定表記で出せる最大", json: `999999999999999.0`, want: str("999999999999999.0")},
		{name: "指数表記になる大きい値", json: `1e15`, want: str("1.0e+15")},
		{name: "仮数が複数桁の指数表記", json: `1.5e300`, want: str("1.5e+300")},
		{name: "桁あふれ", json: `1e400`, want: str("Infinity")},
		{name: "負の桁あふれ", json: `-1e400`, want: str("-Infinity")},
		{name: "真偽値true", json: `true`, want: str("t")},
		{name: "真偽値false", json: `false`, want: str("f")},
		{name: "null", json: `null`},
		{name: "オブジェクト", json: `{"a":1}`},
		{name: "配列", json: `[1]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body struct {
				V request.LooseString `json:"v"`
			}
			if err := json.Unmarshal([]byte(`{"v":`+tt.json+`}`), &body); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}

			got := body.V.Ptr()
			if (got == nil) != (tt.want == nil) || (got != nil && *got != *tt.want) {
				t.Errorf("Ptr() = %s, want %s", show(got), show(tt.want))
			}
		})
	}

	t.Run("キー無し", func(t *testing.T) {
		var body struct {
			V request.LooseString `json:"v"`
		}
		if err := json.Unmarshal([]byte(`{}`), &body); err != nil || body.V.Ptr() != nil {
			t.Errorf("Ptr() = %s, %v, want nil", show(body.V.Ptr()), err)
		}
	})
}

func show(s *string) string {
	if s == nil {
		return "nil"
	}

	return *s
}
