package main

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// goalTaskDirectory は、goalmanagement の TaskDirectory を taskmanagement の公開操作で満たします。
// 両 Context が互いを import しないように、組み立て側に置きます。
type goalTaskDirectory struct {
	taskContext *taskmanagement.Context
}

// newGoalTaskDirectory は、goalmanagement に渡す TaskDirectory を返します。
// taskmanagement は goalmanagement の後に組み立てるため、taskContext は後から設定します。
func newGoalTaskDirectory() *goalTaskDirectory {
	return &goalTaskDirectory{}
}

// FindTaskStatusesByGoalID は、目標に紐づくタスクの状態を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - goalID: 目標の識別子
//   - forUpdate: task-management へそのまま渡す、更新のための取得かの指定
//
// 戻り値:
//   - goalmanagement.TaskStatusSet: タスクの状態の一覧
//   - error: 失敗の内容
func (d *goalTaskDirectory) FindTaskStatusesByGoalID(
	ctx context.Context, goalID uint, forUpdate bool,
) (goalmanagement.TaskStatusSet, error) {
	statuses, err := d.taskContext.FindTaskStatusesByGoalID(ctx, goalID, forUpdate)
	if err != nil {
		return nil, err
	}

	return goalmanagement.TaskStatusSet(statuses), nil
}
