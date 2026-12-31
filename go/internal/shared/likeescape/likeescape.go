// Package likeescape は、部分一致検索の検索語を LIKE のパターンへ埋め込む前にエスケープします。
package likeescape

import "strings"

// Clause は、Escape の結果を使う LIKE の直後に付ける ESCAPE 句です。
// エスケープ文字をバックスラッシュにすると、サーバーの sql_mode の NO_BACKSLASH_ESCAPES の有無で
// 解釈が変わるため、どちらでも同じ意味になる ! を使います。
// 例: "name LIKE ? " + likeescape.Clause
const Clause = "ESCAPE '!'"

// escapeChar は、Clause で指定するエスケープ文字です。
const escapeChar = "!"

// Escape は、s に含まれる !・%・_ の直前に ! を付けた文字列を返します。
//
// 概要:
// 前後の % は付けません。部分一致のパターンは呼び出し側で "%" + Escape(s) + "%" とし、
// LIKE の直後に Clause を付けます。
//
// 引数:
//   - s: 検索語
//
// 戻り値:
//   - string: エスケープした検索語
func Escape(s string) string {
	// エスケープ文字を最初に処理し、後から付けたものを二重にエスケープしない
	s = strings.ReplaceAll(s, escapeChar, escapeChar+escapeChar)
	s = strings.ReplaceAll(s, `%`, escapeChar+`%`)

	return strings.ReplaceAll(s, `_`, escapeChar+`_`)
}
