// Package presentation は、study-log Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/studylog/presentation/handler"
)

// RegisterRoutes は、study-log のエンドポイントを rg（/api/v1のグループ）へ登録します。
//
// 概要:
// どちらのMiddlewareも全ルートに適用します。
//
// 引数:
//   - rg: 登録先のグループ
//   - auth: 認証Middleware
//   - requireStudent: student ロールの確認Middleware
//   - h: 学習ログのHandler
func RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
	h *handler.StudyLogHandler,
) {
	// 他のContextの同じ位置のルートと、タスクのパラメータ名を :id に揃える（違うと登録で panic する）
	logs := rg.Group("/student/tasks/:id/units/:unit_id/study_logs", auth, requireStudent)
	{
		logs.POST("", h.CreateStudyLog)
		logs.PATCH("/:study_log_id", h.CompleteStudyLog)
	}
}
