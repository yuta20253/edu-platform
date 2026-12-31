package service

// ResetTokenDigester は、生のリセットトークンから、DBに保存・照会するダイジェストを算出します。
// 実装は infrastructure/security にあります。
type ResetTokenDigester interface {
	// Digest は、リセットトークンのダイジェストを返します。
	//
	// 引数:
	//   - rawToken: トークンの生の値
	//
	// 戻り値:
	//   - string: ダイジェスト
	Digest(rawToken string) string
}
