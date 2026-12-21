package dto

// RequestPasswordResetCommand はパスワード再設定の依頼の入力です。
type RequestPasswordResetCommand struct {
	Email string
}

// RequestPasswordResetResult は依頼の結果です。Message は結果によらず同じです。
type RequestPasswordResetResult struct {
	Message string
}
