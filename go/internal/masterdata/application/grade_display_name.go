package application

// displayNameOf は、学年の年次から表示名を返します。
//
// 概要:
// 0〜7 は表の year 番目、-1〜-8 は表を末尾から数えた名称（表の 8 + year 番目）、
// それ以外は「不明」です。
//
// 引数:
//   - year: 年次
//
// 戻り値:
//   - string: 表示名
func displayNameOf(year int) string {
	// パッケージレベルの変数は変更できてしまうため、表は関数内に置く
	names := [...]string{
		"中３生",  // 0
		"高１生",  // 1
		"高２生",  // 2
		"高３生",  // 3
		"高卒生",  // 4
		"新高１生", // 5
		"新高２生", // 6
		"新高３生", // 7
	}

	switch {
	case year >= 0 && year < len(names):
		return names[year]
	case year < 0 && year >= -len(names):
		return names[len(names)+year]
	default:
		return "不明"
	}
}
