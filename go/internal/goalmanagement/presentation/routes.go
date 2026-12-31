// Package presentation は、goal-management Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/handler"
)

// RegisterRoutes は、goal-management のエンドポイントを登録します。
//
// 概要:
// auth と requireStudent は、どちらも全ルートに適用します。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証Middleware
//   - requireStudent: student ロールの確認Middleware
//   - goalHandler: 目標のHandler
func RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
	goalHandler *handler.GoalHandler,
) {
	student := rg.Group("/student", auth, requireStudent)
	{
		student.GET("/goals", goalHandler.ListGoals)
		student.GET("/goals/:id", goalHandler.ShowGoal)
		student.POST("/goals", goalHandler.CreateGoal)
		student.PATCH("/goals/:id", goalHandler.UpdateGoal)
		student.DELETE("/goals/:id", goalHandler.DeleteGoal)
	}
}
