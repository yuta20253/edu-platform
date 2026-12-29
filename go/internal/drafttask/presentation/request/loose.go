// Package request は、draft-task のリクエストの入力を表す型と、入力の解釈を提供します。
package request

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
)

// LooseString は、文字列として受ける項目です。数値は10進表記、真偽値は "t"・"f" にします。
// null・オブジェクト・配列・キー無しは未指定です。
type LooseString struct{ value *string }

// LooseInt は、整数として受ける項目です。真偽値は1・0、小数は0の方向へ切り捨てます。
// 文字列は先頭の整数を読み、数字で始まらなければ0です。int に収まらない値は端の値にします。
// null・空白だけの文字列・オブジェクト・配列・キー無しは未指定です。
type LooseInt struct{ value *int }

// Ptr は、値を返します。未指定の場合は nil です。
func (s LooseString) Ptr() *string { return s.value }

// UnmarshalJSON は、JSONの値を文字列へ変換します。
func (s *LooseString) UnmarshalJSON(data []byte) error {
	s.value = nil
	var v string
	switch c := data[0]; {
	case c == '"':
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
	case c == 't' || c == 'f':
		v = string(c)
	case c == '-' || (c >= '0' && c <= '9'):
		v = numberToString(string(data))
	default:
		return nil
	}
	s.value = &v

	return nil
}

// Ptr は、値を返します。未指定の場合は nil です。
func (i LooseInt) Ptr() *int { return i.value }

// UnmarshalJSON は、JSONの値を整数へ変換します。
func (i *LooseInt) UnmarshalJSON(data []byte) error {
	i.value = nil
	var n int
	switch c := data[0]; {
	case c == '"':
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		if strings.TrimSpace(s) == "" {
			return nil
		}
		n = leadingInt(s)
	case c == 't':
		n = 1
	case c == 'f':
		n = 0
	case c == '-' || (c >= '0' && c <= '9'):
		n = truncate(string(data))
	default:
		return nil
	}
	i.value = &n

	return nil
}

// leadingInt は、先頭の空白、符号、数字（_区切り）を整数として読みます。
func leadingInt(s string) int {
	s = strings.TrimLeft(s, " \t\n\v\f\r")
	sign := ""
	if s != "" && (s[0] == '+' || s[0] == '-') {
		sign, s = s[:1], s[1:]
	}

	// 数字が無い場合、n は0。桁あふれの場合、n は符号に応じた端の値になる
	n, _ := strconv.Atoi(sign + leadingDigits(s))

	return n
}

// truncate は、JSONの数値を0の方向へ切り捨てた整数にします。
func truncate(lit string) int {
	if !strings.ContainsAny(lit, ".eE") {
		return leadingInt(lit)
	}

	// 表せない大きさの値は、ParseFloat が無限大を返す
	f, _ := strconv.ParseFloat(lit, 64)
	switch {
	case f >= math.MaxInt:
		return math.MaxInt
	case f <= math.MinInt:
		return math.MinInt
	}

	return int(f)
}

// leadingDigits は、s の先頭から続く半角数字を、数字の間の1つの_を除いて返します。
func leadingDigits(s string) string {
	var b strings.Builder

	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c >= '0' && c <= '9':
			b.WriteByte(c)
		case c == '_' && b.Len() > 0 && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9':
			// 数字に挟まれた1つの_は区切り
		default:
			return b.String()
		}
	}

	return b.String()
}

// numberToString は、JSONの数値を10進表記の文字列にします。小数は 1.5・100.0・1.0e+15 の形です。
func numberToString(lit string) string {
	if lit == "-0" {
		return "0"
	}
	if !strings.ContainsAny(lit, ".eE") {
		return lit
	}

	// 表せない大きさの値は、ParseFloat が無限大を返す
	f, _ := strconv.ParseFloat(lit, 64)
	format := byte('f')
	if abs := max(f, -f); abs != 0 && (abs < 1e-4 || abs >= 1e15) {
		format = 'e'
	}
	text := strconv.FormatFloat(f, format, -1, 64)
	if strings.HasSuffix(text, "Inf") {
		return strings.TrimPrefix(text, "+") + "inity"
	}

	mantissa, exponent, hasExponent := strings.Cut(text, "e")
	if !strings.Contains(mantissa, ".") {
		mantissa += ".0"
	}
	if hasExponent {
		mantissa += "e" + exponent
	}

	return mantissa
}
