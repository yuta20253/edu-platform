// Package presentation は、curriculum Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/presentation/handler"
)

// RegisterRoutes は、curriculum Context のエンドポイントを登録します。
//
// 概要:
// auth と requireStudent は、どちらも全ルートに適用します。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証Middleware
//   - requireStudent: student ロールの確認Middleware
//   - courseHandler: コースのHandler
//   - unitHandler: 単元のHandler
func RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
	courseHandler *handler.CourseHandler,
	unitHandler *handler.UnitHandler,
) {
	student := rg.Group("/student", auth, requireStudent)
	{
		student.GET("/courses", courseHandler.ListCourses)
		// task-management の /tasks/:id と同じ位置は、同じパラメータ名にする（違うと登録で panic する）
		student.GET("/tasks/:id/units/:unit_id", unitHandler.ShowUnitDetail)
	}
}
