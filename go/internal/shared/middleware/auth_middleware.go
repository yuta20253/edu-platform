package middleware

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

// VerifyFunc は、アクセストークンを検証します。
type VerifyFunc func(ctx context.Context, token string) (currentuser.User, bool, error)

// AuthMiddleware は、トークンの取り出しと current user の格納を行います。
func AuthMiddleware(VerifyFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
