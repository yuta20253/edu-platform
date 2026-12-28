// Package presentation は、task-management Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/handler"
)

// RegisterRoutes は、task-management のエンドポイントを rg（/api/v1のグループ）へ登録します。
// auth は認証Middleware、requireStudent は student ロールの確認Middlewareで、
// どちらも全ルートに適用します。
func RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
	taskHandler *handler.TaskHandler,
) {
	student := rg.Group("/student", auth, requireStudent)
	{
		student.GET("/tasks", taskHandler.ListTasks)
		student.GET("/tasks/:id", taskHandler.ShowTask)
		student.POST("/tasks", taskHandler.CreateTask)
		student.PATCH("/tasks/:id", taskHandler.UpdateTask)
	}
}
