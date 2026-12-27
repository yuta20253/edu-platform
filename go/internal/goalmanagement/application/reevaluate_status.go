package application

import (
	"context"
	"fmt"
)

// StatusReevaluator は、紐づくタスクの状態から目標の状態を再評価します。
type StatusReevaluator struct {
	goals  *GoalStore
	tasks  TaskDirectory
	policy *GoalStatusPolicy
}

// NewStatusReevaluator は StatusReevaluator を返します。
func NewStatusReevaluator(
	goals *GoalStore, tasks TaskDirectory, policy *GoalStatusPolicy,
) *StatusReevaluator {
	return &StatusReevaluator{goals: goals, tasks: tasks, policy: policy}
}

// ReevaluateGoalStatus は、目標の状態を再評価し、変わる場合は更新して、再評価後の状態を返します。
// 所有者では絞り込まないため、認可は呼び出し側が行います。
// 呼び出し側のトランザクションがある場合は、それに参加します。目標が無い場合は ErrGoalNotFound です。
func (r *StatusReevaluator) ReevaluateGoalStatus(
	ctx context.Context, goalID uint,
) (GoalStatus, error) {
	goal, err := r.goals.FindByID(ctx, goalID)
	if err != nil {
		return 0, err
	}

	statuses, err := r.tasks.FindTaskStatusesByGoalID(ctx, goalID, false)
	if err != nil {
		return 0, fmt.Errorf("目標のタスクの状態の取得に失敗しました: %w", err)
	}

	status := r.policy.Decide(statuses)
	if status != goal.Status {
		if err := r.goals.UpdateStatus(ctx, goalID, status); err != nil {
			return 0, err
		}
		goal.ApplyStatus(status)
	}

	return goal.Status, nil
}
