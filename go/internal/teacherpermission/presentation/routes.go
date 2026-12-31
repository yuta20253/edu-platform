// Package presentation は teacher-permission Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/presentation/handler"
)

// RegisterRoutes は、/teacher/permissions の3エンドポイントを rg（/api/v1のグループ）へ登録します。
//
// 概要:
// どちらのMiddlewareも全ルートに適用します。
//
// 引数:
//   - rg: 登録先のグループ
//   - auth: 認証Middleware
//   - requireTeacher: teacher ロールの確認Middleware
//   - h: 教員の権限のハンドラ
func RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireTeacher gin.HandlerFunc,
	h *handler.TeacherPermissionHandler,
) {
	permissions := rg.Group("/teacher/permissions", auth, requireTeacher)
	{
		permissions.GET("", h.List)
		permissions.GET("/:id", h.Show)
		permissions.PATCH("/:id", h.Update)
	}
}
