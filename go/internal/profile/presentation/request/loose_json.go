package request

import (
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"
)

type kind int

const (
	kindOther kind = iota
	kindString
	kindNumber
)

// jsonKind は、JSONの値が文字列・数値・それ以外のどれかを返します。
func jsonKind(data []byte) kind {
	if len(data) == 0 {
		return kindOther
	}

	switch c := data[0]; {
	case c == '"':
		return kindString
	case c == '-' || (c >= '0' && c <= '9'):
		return kindNumber
	}

	return kindOther
}

// isIntegerLiteral は、JSONの数値の字面が、小数点も指数も持たない整数かを返します。
func isIntegerLiteral(lit string) bool {
	return !strings.ContainsAny(lit, ".eE")
}

// numberToString は、JSONの数値を、10進表記の文字列にします。
func numberToString(lit string) string {
	if isIntegerLiteral(lit) {
		n, _ := new(big.Int).SetString(lit, 10)

		return n.String()
	}

	f, _ := strconv.ParseFloat(lit, 64)

	return floatToString(f)
}

// numberToInt は、JSONの数値を、小数点以下を切り捨てた整数にします。有限でない値は nil です。
func numberToInt(lit string) *big.Int {
	if isIntegerLiteral(lit) {
		n, _ := new(big.Int).SetString(lit, 10)

		return n
	}

	f, _ := strconv.ParseFloat(lit, 64)
	if math.IsInf(f, 0) || math.IsNaN(f) {
		return nil
	}

	n, _ := new(big.Float).SetFloat64(f).Int(nil)

	return n
}

// isBlank は、s が空、または空白だけかを返します。
func isBlank(s string) bool {
	return strings.TrimFunc(s, unicode.IsSpace) == ""
}
