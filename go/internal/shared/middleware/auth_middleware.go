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

// VerifyFunc は、アクセストークンを検証します。
// ok が偽なら、トークンが無効（署名・有効期限・失効）であることを表します。
// err が非nilなら、検証の途中で起きた技術的な障害（DB障害など）を表します。
type VerifyFunc func(ctx context.Context, token string) (user currentuser.User, ok bool, err error)

// AuthMiddleware は、認証のミドルウェアを返します。
//
// 概要:
// トークンの取り出しと current user の格納だけを行います。
// トークンの検証は verify に委ねます。
//
// 引数:
//   - verify: トークンを検証する関数
//
// 戻り値:
//   - gin.HandlerFunc: ミドルウェア
func AuthMiddleware(verify VerifyFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, found := tokenFromRequest(c.Request)
		if !found {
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

// tokenFromRequest は、リクエストからアクセストークンを取り出します。
//
// 概要:
// Authorization ヘッダーが空でなければ、「Bearer <token>」の形のときだけその値を使い、
// 形が違えばトークン無しとして扱います（Cookie へは切り替えません）。
// ヘッダーが空のときは、Cookie access_token の値を使います。
//
// 引数:
//   - r: HTTPリクエスト
//
// 戻り値:
//   - string: トークン
//   - bool: 取り出せたら真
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
