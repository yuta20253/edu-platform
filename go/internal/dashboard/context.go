// Package dashboard は、生徒のホーム画面の情報をまとめて返す dashboard Context です。
// データは持たず、他Contextの公開操作を参照します。
package dashboard

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/dashboard/application"
	"github.com/yuta20253/edu-platform/go/internal/dashboard/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/dashboard/presentation"
	"github.com/yuta20253/edu-platform/go/internal/dashboard/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering"
)

// Context は、dashboard Context の依存関係を持ちます。
type Context struct {
	dashboardHandler *handler.DashboardHandler
}

// NewContext は、dashboard Context を組み立てます。
func NewContext(
	logger *slog.Logger,
	goals *goalmanagement.Context,
	answers *questionanswering.Context,
) *Context {
	service := application.NewService(
		contextadapter.NewGoalSummaryDirectory(goals),
		contextadapter.NewTodayAnswerCountDirectory(answers),
		logger,
	)

	return &Context{dashboardHandler: handler.NewDashboardHandler(service)}
}

// RegisterRoutes は、dashboard のエンドポイントを登録します。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証Middleware
//   - requireStudent: student ロールの確認Middleware
func (c *Context) RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
) {
	presentation.RegisterRoutes(rg, auth, requireStudent, c.dashboardHandler)
}
