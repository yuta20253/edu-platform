package security_test

import "strings"

type truncationCase struct {
	name    string
	hashed  string
	matches []string
}

func truncationCases() []truncationCase {
	// "あ"は3バイトなので、24文字で72バイト。25文字目の"あ"は73〜75バイト目。
	multibyte := strings.Repeat("あ", 25)
	// 71バイト + "あ"の1バイト目で72バイト目が文字の途中になる。
	midChar := strings.Repeat("a", 71) + "あ"

	return []truncationCase{
		{
			name:   "80バイト",
			hashed: strings.Repeat("a", 80),
			matches: []string{
				strings.Repeat("a", 80),                          // (a) 同じパスワード
				strings.Repeat("a", 72),                          // (b) 先頭72バイトだけ
				strings.Repeat("a", 72) + strings.Repeat("b", 8), // (c) 73バイト目以降が違う
			},
		},
		{
			name:   "73バイト",
			hashed: strings.Repeat("a", 73),
			matches: []string{
				strings.Repeat("a", 73),
				strings.Repeat("a", 72),
				strings.Repeat("a", 72) + "b",
			},
		},
		{
			name:   "128バイト",
			hashed: strings.Repeat("a", 128),
			matches: []string{
				strings.Repeat("a", 128),
				strings.Repeat("a", 72),
				strings.Repeat("a", 72) + strings.Repeat("c", 56),
			},
		},
		{
			name:   "マルチバイト文字の途中で72バイトに達する",
			hashed: midChar,
			matches: []string{
				midChar,
				strings.Repeat("a", 71) + "い", // "あ"と"い"は1バイト目が同じ(0xE3)
				midChar[:72],
			},
		},
		{
			name:   "マルチバイト文字が73バイト目以降にかかる",
			hashed: multibyte,
			matches: []string{
				multibyte,
				strings.Repeat("あ", 24),
				strings.Repeat("あ", 24) + "い",
			},
		},
	}
}
