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
func newGoalTaskDirectory(taskContext *taskmanagement.Context) goalmanagement.TaskDirectory {
	return goalTaskDirectory{taskContext: taskContext}
}

// FindTaskStatusesByGoalID は、目標に紐づくタスクの状態を返します。
func (d goalTaskDirectory) FindTaskStatusesByGoalID(
	ctx context.Context, goalID uint, forUpdate bool,
) (goalmanagement.TaskStatusSet, error) {
	statuses, err := d.taskContext.FindTaskStatusesByGoalID(ctx, goalID, forUpdate)
	if err != nil {
		return nil, err
	}

	return goalmanagement.TaskStatusSet(statuses), nil
}
