package dto

// GetCurrentUserQuery は現在のユーザーの取得の入力です。AccountID は認証済みのアカウントのIDです。
type GetCurrentUserQuery struct {
	AccountID uint
}

// GetCurrentUserResult は現在のユーザーの取得の結果です。
type GetCurrentUserResult struct {
	User UserDetail
}
