package middleware

import (
	"fmt"
	"net/http"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

const forbiddenMsg = "この操作を行う権限がありません"

// RequireRole は、ロールを確認するミドルウェアを返します。
//
// 概要:
// current user のロール・リクエストのパス・メソッドの組を enforcer で判定し、
// 許可されないリクエストを中断します。AuthMiddleware の後段で使います。
// ロールが無ければ401、拒否なら403です。判定の失敗は c.Error に渡します。
//
// 引数:
//   - enforcer: 認可の判定器
//
// 戻り値:
//   - gin.HandlerFunc: ミドルウェア
func RequireRole(enforcer *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := currentuser.RoleFromContext(c.Request.Context())
		if !ok {
			abortUnauthenticated(c)

			return
		}

		allowed, err := enforcer.Enforce(role, c.Request.URL.Path, c.Request.Method)
		if err != nil {
			_ = c.Error(fmt.Errorf("認可の判定に失敗しました: %w", err))
			c.Abort()

			return
		}

		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, ErrorResponse{Errors: []string{forbiddenMsg}})

			return
		}

		c.Next()
	}
}
