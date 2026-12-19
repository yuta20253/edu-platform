package dto

// VerifyAccessTokenQuery はアクセストークン検証の入力です。
type VerifyAccessTokenQuery struct {
	Token string
}

// VerifyAccessTokenResult はアクセストークン検証の結果です。
// Valid が false のとき、AccountID・RoleName は零値です。
type VerifyAccessTokenResult struct {
	Valid     bool
	AccountID uint
	RoleName  string
}
