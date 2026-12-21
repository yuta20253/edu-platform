package dto

// IssuePasswordSetupTokenCommand はパスワード設定トークンの発行の入力です。
type IssuePasswordSetupTokenCommand struct {
	AccountID uint
}

// IssuePasswordSetupTokenResult は発行の結果です。
type IssuePasswordSetupTokenResult struct {
	// RawToken は、メールに載せる生のトークンです。
	RawToken string
}
