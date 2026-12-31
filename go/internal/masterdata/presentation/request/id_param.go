// Package request は、master-data Context のリクエストの入力を表す型と、入力の解釈を提供します。
package request

import (
	"strconv"
	"strings"
)

// ParseID は、クエリ・パスパラメータの文字列を識別子として解釈します。
//
// 概要:
// Rubyの整数変換と同じ規則で、先頭の空白を読み飛ばし、任意の+・-の後に続く半角数字を、
// 数字の間の1つの_を区切りとして読み飛ばしながら10進数として読みます。
// 解釈できない値・負の値・uintで表せない値は0を返します。
// 0はどの行にも一致しない識別子として扱います。
//
// 引数:
//   - raw: クエリ・パスパラメータの文字列
//
// 戻り値:
//   - uint: 識別子
func ParseID(raw string) uint {
	s := strings.TrimLeft(raw, " \t\n\v\f\r")

	negative := false
	if s != "" && (s[0] == '+' || s[0] == '-') {
		negative = s[0] == '-'
		s = s[1:]
	}

	digits := leadingDigits(s)
	if digits == "" || negative {
		return 0
	}

	id, err := strconv.ParseUint(digits, 10, strconv.IntSize)
	if err != nil {
		return 0
	}

	return uint(id)
}

// leadingDigits は、s の先頭から続く半角数字を、数字の間の1つの_を除いて返します。
//
// 引数:
//   - s: 文字列
//
// 戻り値:
//   - string: 数字の並び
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
