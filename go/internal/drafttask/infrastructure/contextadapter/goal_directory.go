// Package contextadapter は、draft-task が依存する他Contextへの参照を、相手の公開操作で満たします。
package contextadapter

import (
	"context"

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
// 概要:
// 削除済みの目標は偽です。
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
