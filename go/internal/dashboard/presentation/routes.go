// Package presentation は、dashboard のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/dashboard/presentation/handler"
)

// RegisterRoutes は、dashboard のエンドポイントを rg（/api/v1のグループ）へ登録します。
//
// 引数:
//   - rg: 登録先のグループ
//   - auth: 認証Middleware
//   - requireStudent: student ロールの確認Middleware
//   - h: ダッシュボードのHandler
func RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
	h *handler.DashboardHandler,
) {
	rg.GET("/student/dashboard", auth, requireStudent, h.ShowDashboard)
}
