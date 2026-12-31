// Package presentation は、draft-task Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/handler"
)

// RegisterRoutes は、draft-task のエンドポイントを登録します。
//
// 概要:
// auth と requireStudent は、どちらも全ルートに適用します。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証Middleware
//   - requireStudent: student ロールの確認Middleware
//   - draftTaskHandler: 下書きタスクのHandler
func RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
	draftTaskHandler *handler.DraftTaskHandler,
) {
	student := rg.Group("/student", auth, requireStudent)
	{
		student.GET("/draft_tasks/:id", draftTaskHandler.ShowDraftTask)
		student.POST("/draft_tasks", draftTaskHandler.CreateDraftTask)
	}
}
