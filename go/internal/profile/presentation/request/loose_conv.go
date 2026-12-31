package request

import (
	"math"
	"math/big"
	"strconv"
	"strings"
)

// parseIntPrefix は、文字列の先頭にある10進の整数部分を読み取ります。
//
// 概要:
// 先頭のASCII空白を読み飛ばし、符号と0dの接頭辞を許し、数字の間の1つのアンダースコアを許します。
//
// 引数:
//   - s: 文字列
//
// 戻り値:
//   - *big.Int: 整数。先頭が数字でなければ0
func parseIntPrefix(s string) *big.Int {
	i := 0
	for i < len(s) && strings.IndexByte(" \t\n\v\f\r", s[i]) >= 0 {
		i++
	}

	negative := false
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		negative = s[i] == '-'
		i++
	}

	if i+2 < len(s) && s[i] == '0' && (s[i+1] == 'd' || s[i+1] == 'D') && isDigit(s[i+2]) {
		i += 2
	}

	var digits strings.Builder
	for ; i < len(s); i++ {
		switch {
		case isDigit(s[i]):
			digits.WriteByte(s[i])
		case s[i] == '_' && digits.Len() > 0 && i+1 < len(s) && isDigit(s[i+1]):
		default:
			return digitsToInt(digits.String(), negative)
		}
	}

	return digitsToInt(digits.String(), negative)
}

func isDigit(c byte) bool { return c >= '0' && c <= '9' }

// digitsToInt は、10進の数字列を符号付きの整数にします。
//
// 引数:
//   - digits: 数字の並び
//   - negative: 負の値なら真
//
// 戻り値:
//   - *big.Int: 整数
func digitsToInt(digits string, negative bool) *big.Int {
	n, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return new(big.Int)
	}

	if negative {
		n.Neg(n)
	}

	return n
}

// floatToString は、小数を10進表記の文字列にします。
//
// 概要:
// 最短の桁数で表し、10進の指数が -4 より大きく 15 以下のときは固定小数点、
// それ以外は 1.0e+15 の形の指数表記にします。
//
// 引数:
//   - f: 小数
//
// 戻り値:
//   - string: 文字列
func floatToString(f float64) string {
	switch {
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	}

	sign := ""
	if math.Signbit(f) {
		sign = "-"
		f = -f
	}

	// 例: 1.5e+03 → 仮数の数字 "15"、小数点の位置 decpt = 4
	mantissa, expPart, _ := strings.Cut(strconv.FormatFloat(f, 'e', -1, 64), "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	exp, _ := strconv.Atoi(expPart)
	decpt := exp + 1

	if f == 0 {
		return sign + "0.0"
	}

	if decpt > -4 && decpt <= 15 {
		return sign + fixedNotation(digits, decpt)
	}

	rest := digits[1:]
	if rest == "" {
		rest = "0"
	}

	expSign := "+"
	if exp < 0 {
		expSign = "-"
		exp = -exp
	}

	return sign + digits[:1] + "." + rest + "e" + expSign + leftPad2(strconv.Itoa(exp))
}

// fixedNotation は、数字 digits を、小数点の位置 decpt の固定小数点表記にします。
//
// 引数:
//   - digits: 数字の並び
//   - decpt: 小数点の位置
//
// 戻り値:
//   - string: 文字列
func fixedNotation(digits string, decpt int) string {
	switch {
	case decpt <= 0:
		return "0." + strings.Repeat("0", -decpt) + digits
	case decpt >= len(digits):
		return digits + strings.Repeat("0", decpt-len(digits)) + ".0"
	}

	return digits[:decpt] + "." + digits[decpt:]
}

func leftPad2(s string) string {
	if len(s) < 2 {
		return "0" + s
	}

	return s
}
