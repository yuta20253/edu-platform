// Package presentation は、profile Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/profile/presentation/handler"
)

// RegisterRoutes は、PATCH /profile を登録します。
//
// 概要:
// 認証が必要なため auth を適用します。ロールによる制限は行いません。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証ミドルウェア
//   - h: プロフィールのHandler
func RegisterRoutes(rg *gin.RouterGroup, auth gin.HandlerFunc, h *handler.ProfileHandler) {
	authenticated := rg.Group("")
	authenticated.Use(auth)
	{
		authenticated.PATCH("/profile", h.UpdateProfile)
	}
}
