package contextadapter

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
)

// GoalStatusReevaluator は、goal-management の公開操作で目標の状態を再評価します。
type GoalStatusReevaluator struct {
	goals *goalmanagement.Context
}

// NewGoalStatusReevaluator は GoalStatusReevaluator を返します。
func NewGoalStatusReevaluator(goals *goalmanagement.Context) *GoalStatusReevaluator {
	return &GoalStatusReevaluator{goals: goals}
}

// ReevaluateGoalStatus は、目標の状態を再評価します。
func (r *GoalStatusReevaluator) ReevaluateGoalStatus(ctx context.Context, goalID uint) error {
	_, err := r.goals.ReevaluateGoalStatus(ctx, goalID)

	return err
}
