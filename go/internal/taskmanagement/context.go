// Package taskmanagement は、生徒のタスクを扱う task-management Context です。
// 生徒向けのタスクの操作と、他Contextへ公開する参照・状態変更の操作を提供します。
package taskmanagement

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/handler"
)

// Context は、task-management Context の依存関係と公開操作を持ちます。
type Context struct {
	svc         *application.Service
	taskHandler *handler.TaskHandler
}

// NewContext は、task-management Context を組み立てます。
func NewContext(
	db *gorm.DB,
	goals *goalmanagement.Context,
	units UnitDirectory,
	startedUnits StartedUnitDirectory,
) *Context {
	tasks := application.NewTaskStore(db)
	links := application.NewTaskUnitLinkStore(db)

	return &Context{
		svc: application.NewService(
			gormtx.NewTransactionManager(db), tasks, links, contextadapter.NewGoalStatusReevaluator(goals),
		),
		taskHandler: handler.NewTaskHandler(
			db, tasks, links, application.NewTaskUnitRelationPolicy(),
			contextadapter.NewGoalDirectory(goals), units, startedUnits,
		),
	}
}

// RegisterRoutes は、task-management のエンドポイントを登録します。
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
	presentation.RegisterRoutes(rg, auth, requireStudent, c.taskHandler)
}

// StartTask は、未着手のタスクを進行中にして目標の状態を再評価し、変更後の状態を返します。
//
// 概要:
// 所有者では絞り込まないため、認可は呼び出し側が行います。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//
// 戻り値:
//   - TaskStatus: タスクの状態
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
func (c *Context) StartTask(ctx context.Context, taskID uint) (TaskStatus, error) {
	return c.svc.StartTask(ctx, taskID)
}

// UpdateTaskStatus は、タスクの状態を変更します。
//
// 概要:
// 目標の状態は再評価しません。所有者では絞り込まないため、認可は呼び出し側が行います。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - status: 指定の状態
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
func (c *Context) UpdateTaskStatus(ctx context.Context, taskID uint, status TaskStatus) error {
	return c.svc.UpdateTaskStatus(ctx, taskID, status)
}

// VerifyTaskUnit は、タスクが利用者のもので、単元が紐づいていることを確かめます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - unitID: 単元の識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
//   - ErrTaskUnitNotLinked: 単元が紐づいていない
func (c *Context) VerifyTaskUnit(ctx context.Context, taskID, unitID, userID uint) error {
	return c.svc.VerifyTaskUnit(ctx, taskID, unitID, userID)
}

// FindTask は、利用者のタスクの参照を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - TaskRef: タスクの参照
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
func (c *Context) FindTask(ctx context.Context, taskID, userID uint) (TaskRef, error) {
	return c.svc.FindTask(ctx, taskID, userID)
}

// FindTaskUnitIDs は、タスクに紐づく単元の識別子を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//
// 戻り値:
//   - []uint: 単元の識別子
//   - error: 失敗の内容
func (c *Context) FindTaskUnitIDs(ctx context.Context, taskID uint) ([]uint, error) {
	return c.svc.FindTaskUnitIDs(ctx, taskID)
}

// FindTasksInPeriod は、期限日が from から to までのタスクを返します。
//
// 概要:
// 両端の日を含みます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - []TaskSchedule: タスクの一覧
//   - error: 失敗の内容
func (c *Context) FindTasksInPeriod(
	ctx context.Context, userID uint, from, to time.Time,
) ([]TaskSchedule, error) {
	return c.svc.FindTasksInPeriod(ctx, userID, from, to)
}

// FindTaskStatusesByGoalID は、目標に紐づくタスクの状態の名前を返します。
//
// 概要:
// forUpdate が真のときは対象の行を排他ロックするため、呼び出し側のトランザクションの内側で呼びます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - goalID: 目標の識別子
//   - forUpdate: 対象の行を排他ロックするなら真
//
// 戻り値:
//   - []string: 状態の名前
//   - error: 失敗の内容
func (c *Context) FindTaskStatusesByGoalID(
	ctx context.Context, goalID uint, forUpdate bool,
) ([]string, error) {
	return c.svc.FindTaskStatusesByGoalID(ctx, goalID, forUpdate)
}

// CountTasks は、利用者のタスクの件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - TaskCountStats: 件数
//   - error: 失敗の内容
func (c *Context) CountTasks(ctx context.Context, userID uint) (TaskCountStats, error) {
	return c.svc.CountTasks(ctx, userID)
}

// CountTasksByDueDate は、期限日が from から to までの、利用者のタスクの件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - TaskCountStats: 件数
//   - error: 失敗の内容
func (c *Context) CountTasksByDueDate(
	ctx context.Context, userID uint, from, to time.Time,
) (TaskCountStats, error) {
	return c.svc.CountTasksByDueDate(ctx, userID, from, to)
}

// CountTasksForUsers は、複数の利用者のタスクの件数の合計を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: 利用者の識別子の集合
//
// 戻り値:
//   - TaskCountStats: 件数の合計
//   - error: 失敗の内容
func (c *Context) CountTasksForUsers(
	ctx context.Context, userIDs []uint,
) (TaskCountStats, error) {
	return c.svc.CountTasksForUsers(ctx, userIDs)
}
