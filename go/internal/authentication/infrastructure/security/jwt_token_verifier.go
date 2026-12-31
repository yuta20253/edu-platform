package security

import (
	"strconv"

	"github.com/golang-jwt/jwt/v5"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
)

// JWTTokenVerifier は usecase.TokenVerifier の JWT（HS256）実装です。
type JWTTokenVerifier struct {
	secretKey []byte
}

// NewJWTTokenVerifier は、secretKey で署名を検証する JWTTokenVerifier を返します。
func NewJWTTokenVerifier(secretKey string) *JWTTokenVerifier {
	return &JWTTokenVerifier{secretKey: []byte(secretKey)}
}

// Verify は、署名（HS256のみ）・有効期限・scp（user）を検証し、sub を AccountID にして返します。
//
// 概要:
// aud は検証しません。
//
// 引数:
//   - token: アクセストークン
//
// 戻り値:
//   - usecase.TokenClaims: トークンの内容
//   - bool: いずれかが不正な場合と、sub が数値でない場合は偽
func (v *JWTTokenVerifier) Verify(token string) (claims usecase.TokenClaims, ok bool) {
	parsed := &tokenClaims{}

	_, err := jwt.ParseWithClaims(token, parsed, func(*jwt.Token) (any, error) {
		return v.secretKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil || parsed.Scope != tokenScope {
		return usecase.TokenClaims{}, false
	}

	accountID, err := strconv.ParseUint(parsed.Subject, 10, 0)
	if err != nil {
		return usecase.TokenClaims{}, false
	}

	return usecase.TokenClaims{AccountID: uint(accountID), JTI: parsed.ID}, true
}
