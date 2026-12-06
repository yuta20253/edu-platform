package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

const (
	accessTokenCookieName = "access_token"
	bearerPrefix          = "Bearer "
	unauthenticatedMsg    = "ログインしてください"
)

// VerifyFunc はアクセストークンを検証します。
// ok == false はトークンが無効（署名・有効期限・失効）であることを、
// err != nil は検証の途中で起きた技術的障害（DB障害等）を表します。
type VerifyFunc func(ctx context.Context, token string) (currentuser.User, bool, error)

// AuthMiddleware はトークンの取り出しと current user の格納だけを行います。
// トークンの検証は verify に委ねます。
func AuthMiddleware(verify VerifyFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := tokenFromRequest(c.Request)
		if !ok {
			abortUnauthenticated(c)

			return
		}

		user, ok, err := verify(c.Request.Context(), token)
		if err != nil {
			_ = c.Error(err)
			c.Abort()

			return
		}

		if !ok {
			abortUnauthenticated(c)

			return
		}

		c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
		c.Next()
	}
}

// tokenFromRequest はトークンを取り出します。
// Authorization ヘッダーが空でなければ「Bearer <token>」の形のときだけその値を使い、
// 形が違えばトークン無しとして扱います（Cookieへ切り替えません）。
// ヘッダーが空のときは Cookie access_token の値を使います。
func tokenFromRequest(r *http.Request) (string, bool) {
	if header := r.Header.Get("Authorization"); header != "" {
		token, found := strings.CutPrefix(header, bearerPrefix)
		if !found || token == "" {
			return "", false
		}

		return token, true
	}

	cookie, err := r.Cookie(accessTokenCookieName)
	if err != nil || cookie.Value == "" {
		return "", false
	}

	return cookie.Value, true
}

func abortUnauthenticated(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{Errors: []string{unauthenticatedMsg}})
}
