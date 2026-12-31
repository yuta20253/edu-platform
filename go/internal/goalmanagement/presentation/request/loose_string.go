package request

import (
	"encoding/json"
	"math"
	"math/big"
	"strconv"
	"strings"
)

// LooseString は、文字列として受ける項目です。値の有無を持ちます。
// 文字列はそのまま、数値は10進表記の文字列、真偽値は "t"・"f" にします。
// null・オブジェクト・配列・キー無しは、未指定です。
type LooseString struct {
	value *string
}

// Ptr は、値を返します。
//
// 戻り値:
//   - *string: 値。未指定の場合は nil
func (s LooseString) Ptr() *string { return s.value }

// UnmarshalJSON は、JSONの値を文字列へ変換します。変換できない値でもエラーにしません。
func (s *LooseString) UnmarshalJSON(data []byte) error {
	s.value = nil
	if len(data) == 0 {
		return nil
	}

	var v string
	switch c := data[0]; {
	case c == '"':
		if err := json.Unmarshal(data, &v); err != nil {
			return err
		}
	case c == 't':
		v = "t"
	case c == 'f':
		v = "f"
	case c == '-' || (c >= '0' && c <= '9'):
		v = numberToString(string(data))
	default:
		return nil
	}

	s.value = &v

	return nil
}

// numberToString は、JSONの数値を、10進表記の文字列にします。
//
// 引数:
//   - lit: JSONの数値の表記
//
// 戻り値:
//   - string: 文字列
func numberToString(lit string) string {
	if !strings.ContainsAny(lit, ".eE") {
		if n, ok := new(big.Int).SetString(lit, 10); ok {
			return n.String()
		}
	}

	// 表せない大きさの値は、ParseFloat が無限大を返す
	f, _ := strconv.ParseFloat(lit, 64)

	return floatToString(f)
}

// floatToString は、小数を10進表記の文字列にします。
//
// 概要:
// 最短の桁数で表し、小数点の位置が -4 より大きく 15 以下のときは固定小数点、
// それ以外は 1.0e+15 の形にします。
//
// 引数:
//   - f: 小数
//
// 戻り値:
//   - string: 文字列
func floatToString(f float64) string {
	if math.IsInf(f, 1) {
		return "Infinity"
	}
	if math.IsInf(f, -1) {
		return "-Infinity"
	}

	sign := ""
	if math.Signbit(f) {
		sign, f = "-", -f
	}
	if f == 0 {
		return sign + "0.0"
	}

	// 例: 1.5e+03 は、仮数の数字が "15"、小数点の位置が 4
	mantissa, expPart, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, 64), "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	exp, _ := strconv.Atoi(expPart)
	point := exp + 1

	if point > -4 && point <= 15 {
		return sign + fixedNotation(digits, point)
	}

	rest := digits[1:]
	if rest == "" {
		rest = "0"
	}
	expSign := "+"
	if exp < 0 {
		expSign, exp = "-", -exp
	}
	expDigits := strconv.Itoa(exp)
	if len(expDigits) < 2 {
		expDigits = "0" + expDigits
	}

	return sign + digits[:1] + "." + rest + "e" + expSign + expDigits
}

// fixedNotation は、数字 digits を、小数点の位置 point の固定小数点表記にします。
//
// 引数:
//   - digits: 数字の並び
//   - point: 小数点の位置
//
// 戻り値:
//   - string: 文字列
func fixedNotation(digits string, point int) string {
	switch {
	case point <= 0:
		return "0." + strings.Repeat("0", -point) + digits
	case point >= len(digits):
		return digits + strings.Repeat("0", point-len(digits)) + ".0"
	}

	return digits[:point] + "." + digits[point:]
}
