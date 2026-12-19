package dto

// LogoutCommand はログアウトの入力です。AccountID は認証済みのアカウントのIDです。
type LogoutCommand struct {
	AccountID uint
}

// LogoutResult はログアウトの結果です。
type LogoutResult struct {
	Message string
}
