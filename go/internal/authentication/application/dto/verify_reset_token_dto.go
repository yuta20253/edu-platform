package dto

// VerifyResetTokenQuery はリセットトークンの検証の入力です。
type VerifyResetTokenQuery struct {
	ResetPasswordToken string
}

// VerifyResetTokenResult はトークンが有効な場合の結果です。
type VerifyResetTokenResult struct {
	Message string
}
