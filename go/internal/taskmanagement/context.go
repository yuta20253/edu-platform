// Package taskmanagement は、生徒のタスクを扱う task-management Context です。
// 現在は、目標に紐づくタスクの状態を他Contextへ公開する操作だけを提供します。
package taskmanagement

import (
	"context"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

// Context は、task-management Context の依存関係と公開操作を持ちます。
type Context struct {
	svc *application.Service
}

// NewContext は、task-management Context を組み立てます。
func NewContext(db *gorm.DB) *Context {
	return &Context{svc: application.NewService(
		application.NewTaskStore(db), application.NewTaskUnitLinkStore(db), nil,
	)}
}

// FindTaskStatusesByGoalID は、目標に紐づくタスクの状態の名前を返します。
// forUpdate が真のときは対象の行を排他ロックするため、呼び出し側のトランザクションの内側で呼びます。
func (c *Context) FindTaskStatusesByGoalID(
	ctx context.Context, goalID uint, forUpdate bool,
) ([]string, error) {
	return c.svc.FindTaskStatusesByGoalID(ctx, goalID, forUpdate)
}
