package dto

import "time"

// LoginQuery はログインの入力です。
type LoginQuery struct {
	Email    string
	Password string
}

// LoginResult はログインの結果です。Token は発行したアクセストークン、ExpiresAt はその有効期限です。
type LoginResult struct {
	User      UserDetail
	Token     string
	ExpiresAt time.Time
}
