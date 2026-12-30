package contextadapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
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
// 呼び出し側のトランザクションがある場合は、それに参加します。
// 目標が無い場合は domain.ErrGoalNotFound です。
func (r *GoalStatusReevaluator) ReevaluateGoalStatus(ctx context.Context, goalID uint) error {
	_, err := r.goals.ReevaluateGoalStatus(ctx, goalID)
	if errors.Is(err, goalmanagement.ErrGoalNotFound) {
		return domain.ErrGoalNotFound
	}
	if err != nil {
		return fmt.Errorf("目標の状態の再評価に失敗しました: %w", err)
	}

	return nil
}
