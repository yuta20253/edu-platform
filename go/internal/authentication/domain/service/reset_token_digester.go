package service

// ResetTokenDigester は、生のリセットトークンから、DBに保存・照会するダイジェストを算出します。
// 実装は infrastructure/security にあります。
type ResetTokenDigester interface {
	Digest(rawToken string) string
}
