// Package drafttask は、生徒の下書きタスクを扱う draft-task Context です。
package drafttask

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
)

// Context は、draft-task Context の依存関係を持ちます。
type Context struct {
	draftTaskHandler *handler.DraftTaskHandler
}

// NewContext は、draft-task Context を組み立てます。
func NewContext(
	db *gorm.DB,
	goalContext *goalmanagement.Context,
	curriculumContext *curriculum.Context,
) *Context {
	return &Context{
		draftTaskHandler: handler.NewDraftTaskHandler(
			db, application.NewDraftTaskStore(db), application.NewDraftTaskUnitStore(db),
			contextadapter.NewGoalDirectory(goalContext),
			contextadapter.NewUnitDirectory(curriculumContext),
		),
	}
}

// RegisterRoutes は、draft-task のエンドポイントを登録します。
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
	presentation.RegisterRoutes(rg, auth, requireStudent, c.draftTaskHandler)
}
