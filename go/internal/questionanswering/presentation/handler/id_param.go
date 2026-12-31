// Package handler は、question-answering Context のHTTPのHandlerです。
package handler

import (
	"strconv"
	"strings"
)

// parseID は、パスパラメータやクエリの値の文字列を識別子として解釈します。
//
// 概要:
// 先頭の空白を読み飛ばし、任意の+・-の後に続く半角数字を、数字の間の1つの_を区切りとして
// 読み飛ばしながら10進数として読みます。
// 0はどの行にも一致しない識別子として扱います。
//
// 引数:
//   - raw: 読み取る文字列
//
// 戻り値:
//   - uint: 識別子。解釈できない値・負の値・uintで表せない値は0
func parseID(raw string) uint {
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
//   - s: 読み取る文字列
//
// 戻り値:
//   - string: 取り出した数字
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
