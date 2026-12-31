// Package contextadapter は、task-management が依存する他Contextへの参照を、
// 相手の公開操作で満たします。
package contextadapter

import (
	"context"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
)

// GoalDirectory は、goal-management の公開操作で目標を参照します。
type GoalDirectory struct {
	goals *goalmanagement.Context
}

// NewGoalDirectory は GoalDirectory を返します。
func NewGoalDirectory(goals *goalmanagement.Context) *GoalDirectory {
	return &GoalDirectory{goals: goals}
}

// IsOwnedByUser は、目標が利用者のものかを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - goalID: 目標の識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - bool: 利用者のものなら真
//   - error: 失敗の内容
func (d *GoalDirectory) IsOwnedByUser(ctx context.Context, goalID, userID uint) (bool, error) {
	_, found, err := d.goals.FindUserGoal(ctx, goalID, userID)

	return found, err
}

// FindDueDate は、利用者の目標の期限日を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - goalID: 目標の識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - *time.Time: 期限日。未設定の場合は nil
//   - bool: 目標が無い場合は偽
//   - error: 失敗の内容
func (d *GoalDirectory) FindDueDate(
	ctx context.Context, goalID, userID uint,
) (dueDate *time.Time, found bool, err error) {
	ref, found, err := d.goals.FindUserGoal(ctx, goalID, userID)

	return ref.DueDate, found, err
}
