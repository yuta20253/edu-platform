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
func (d *GoalDirectory) IsOwnedByUser(ctx context.Context, goalID, userID uint) (bool, error) {
	_, found, err := d.goals.FindUserGoal(ctx, goalID, userID)

	return found, err
}

// FindDueDate は、利用者の目標の期限日を返します。目標が無い場合は found が偽です。
// 期限日が未設定の場合は dueDate が nil です。
func (d *GoalDirectory) FindDueDate(
	ctx context.Context, goalID, userID uint,
) (dueDate *time.Time, found bool, err error) {
	ref, found, err := d.goals.FindUserGoal(ctx, goalID, userID)

	return ref.DueDate, found, err
}
