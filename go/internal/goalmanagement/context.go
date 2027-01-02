// Package goalmanagement は、生徒の学習目標を扱う goal-management Context です。
// 生徒向けの目標の操作と、他Contextへ公開する参照・再評価の操作を提供します。
package goalmanagement

import (
	"context"
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/handler"
)

// 組み立て側と他Contextへ渡す型です。application の型を再公開します。
type (
	// TaskDirectory は、タスクを管理する Context への参照です。
	TaskDirectory = application.TaskDirectory
	// TaskStatusSet は、目標に紐づくタスクの状態の集まりです。
	TaskStatusSet = application.TaskStatusSet
	// GoalStatus は、目標の状態です。
	GoalStatus = application.GoalStatus
	// GoalRef は、目標の参照です。
	GoalRef = application.GoalRef
	// GoalSchedule は、目標の予定です。
	GoalSchedule = application.GoalSchedule
	// GoalSummary は、状態と日付を文字列にした目標です。
	GoalSummary = application.GoalSummary
	// TaskSummary は、目標に紐づくタスクです。
	TaskSummary = application.TaskSummary
	// UnitSummary は、タスクに紐づく単元です。
	UnitSummary = application.UnitSummary
	// CourseSummary は、単元が属するコースです。
	CourseSummary = application.CourseSummary
)

// ErrGoalNotFound は、目標が無いエラーです。application のエラーを再公開します。
var ErrGoalNotFound = application.ErrGoalNotFound

// Context は、goal-management Context の依存関係と公開操作を持ちます。
type Context struct {
	goals       *application.GoalStore
	units       application.UnitDirectory
	reevaluator *application.StatusReevaluator
	goalHandler *handler.GoalHandler
}

// NewContext は、goal-management Context を組み立てます。
func NewContext(db *gorm.DB, tasks TaskDirectory, curriculumContext *curriculum.Context) *Context {
	goals := application.NewGoalStore(db)
	units := contextadapter.NewUnitDirectory(curriculumContext)

	return &Context{
		goals:       goals,
		units:       units,
		reevaluator: application.NewStatusReevaluator(goals, tasks),
		goalHandler: handler.NewGoalHandler(db, goals, tasks, units),
	}
}

// RegisterRoutes は、goal-management のエンドポイントを登録します。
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
	presentation.RegisterRoutes(rg, auth, requireStudent, c.goalHandler)
}

// ReevaluateGoalStatus は、目標の状態を再評価し、再評価後の状態を返します。
//
// 概要:
// 状態が変わる場合は更新します。所有者では絞り込まないため、認可は呼び出し側が行います。
// 呼び出し側のトランザクションがある場合は、それに参加します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - goalID: 目標の識別子
//
// 戻り値:
//   - GoalStatus: 再評価後の状態
//   - error: 失敗の内容
//
// エラー:
//   - ErrGoalNotFound: 目標が無い
func (c *Context) ReevaluateGoalStatus(ctx context.Context, goalID uint) (GoalStatus, error) {
	return c.reevaluator.ReevaluateGoalStatus(ctx, goalID)
}

// FindGoalsInPeriod は、期限日が from から to までの目標を返します。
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
//   - []GoalSchedule: 目標の一覧
//   - error: 失敗の内容
func (c *Context) FindGoalsInPeriod(
	ctx context.Context, userID uint, from, to time.Time,
) ([]GoalSchedule, error) {
	goals, err := c.goals.FindByUserIDAndDueDateRange(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}

	schedules := make([]GoalSchedule, 0, len(goals))
	for _, g := range goals {
		// 期限日で絞り込んだ結果のため、期限日は必ずある
		schedules = append(schedules, GoalSchedule{
			ID: g.ID, Title: g.Title, DueDate: *g.DueDate.Ptr(), Status: g.Status.String(),
		})
	}

	return schedules, nil
}

// FindUserGoal は、userID が持つ目標の参照を返します。
//
// 概要:
// 目標が無い、削除済み、他のユーザーのものである場合は、found が偽でエラーにしません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - goalID: 目標の識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - GoalRef: 目標の参照
//   - bool: 見つかれば真
//   - error: 失敗の内容
func (c *Context) FindUserGoal(
	ctx context.Context, goalID, userID uint,
) (ref GoalRef, found bool, err error) {
	goal, err := c.goals.FindSummaryByIDAndUserID(ctx, goalID, userID)
	if errors.Is(err, application.ErrGoalNotFound) {
		return GoalRef{}, false, nil
	}
	if err != nil {
		return GoalRef{}, false, err
	}

	return GoalRef{ID: goal.ID, DueDate: goal.DueDate.Ptr()}, true, nil
}
