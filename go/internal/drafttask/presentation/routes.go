// Package presentation は、draft-task Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/handler"
)

// RegisterRoutes は、draft-task のエンドポイントを rg（/api/v1のグループ）へ登録します。
// auth は認証Middleware、requireStudent は student ロールの確認Middlewareで、
// どちらも全ルートに適用します。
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
