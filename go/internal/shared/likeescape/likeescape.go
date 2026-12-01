// Package likeescape は、部分一致検索の検索語を LIKE のパターンへ埋め込む前にエスケープします。
package likeescape

import "strings"

// Escape は、s に含まれる \・%・_ の直前に \ を付けた文字列を返します。
// 前後の % は付けません。部分一致のパターンは呼び出し側で "%" + Escape(s) + "%" とします。
func Escape(s string) string {
	// \ を最初に処理し、後から付けた \ を二重にエスケープしない
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `%`, `\%`)

	return strings.ReplaceAll(s, `_`, `\_`)
}
