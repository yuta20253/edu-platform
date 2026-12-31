package security

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// tokenScope は、アクセストークンの scp claim の値です。
	tokenScope = "user"
	// tokenLifetime は、アクセストークンの有効期間です。
	tokenLifetime = 24 * time.Hour
)

// tokenClaims は、アクセストークンの claim です。aud は含めません。
type tokenClaims struct {
	Scope string `json:"scp"`
	jwt.RegisteredClaims
}

// JWTTokenIssuer は usecase.TokenIssuer の JWT（HS256）実装です。
type JWTTokenIssuer struct {
	secretKey []byte
}

// NewJWTTokenIssuer は、secretKey で署名する JWTTokenIssuer を返します。
func NewJWTTokenIssuer(secretKey string) *JWTTokenIssuer {
	return &JWTTokenIssuer{secretKey: []byte(secretKey)}
}

// Issue は、アカウントIDと jti を持つアクセストークンを発行します。
//
// 概要:
// claim は sub（アカウントIDの文字列）・scp（user）・jti・iat・exp（発行から1日）です。
//
// 引数:
//   - accountID: アカウントの識別子
//   - jti: トークンの識別子
//
// 戻り値:
//   - string: アクセストークン
//   - time.Time: 有効期限。トークンの exp と同じ時刻
//   - error: 失敗の内容
func (i *JWTTokenIssuer) Issue(
	_ context.Context,
	accountID uint,
	jti string,
) (token string, expiresAt time.Time, err error) {
	issuedAt := jwt.NewNumericDate(time.Now())
	expiresAtDate := jwt.NewNumericDate(issuedAt.Add(tokenLifetime))

	claims := tokenClaims{
		Scope: tokenScope,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   fmt.Sprint(accountID),
			ID:        jti,
			IssuedAt:  issuedAt,
			ExpiresAt: expiresAtDate,
		},
	}

	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(i.secretKey)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("アクセストークンの署名に失敗しました: %w", err)
	}

	return signed, expiresAtDate.Time, nil
}
