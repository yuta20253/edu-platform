package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// TaskStatusUpdater は、task-management の公開操作でタスクの状態を更新します。
type TaskStatusUpdater struct {
	tasks *taskmanagement.Context
}

// NewTaskStatusUpdater は TaskStatusUpdater を返します。
func NewTaskStatusUpdater(tasks *taskmanagement.Context) *TaskStatusUpdater {
	return &TaskStatusUpdater{tasks: tasks}
}

// UpdateTaskStatus は、タスクの状態を progress にします。
// 呼び出し側のトランザクションがある場合は、それに参加します。
func (u *TaskStatusUpdater) UpdateTaskStatus(
	ctx context.Context, taskID uint, progress valueobject.TaskProgress,
) error {
	var status taskmanagement.TaskStatus
	switch progress {
	case valueobject.TaskProgressNotStarted:
		status = taskmanagement.TaskStatusNotStarted
	case valueobject.TaskProgressInProgress:
		status = taskmanagement.TaskStatusInProgress
	case valueobject.TaskProgressCompleted:
		status = taskmanagement.TaskStatusCompleted
	default:
		return fmt.Errorf("タスクの状態が不正です: %d", progress)
	}

	return taskError(u.tasks.UpdateTaskStatus(ctx, taskID, status))
}
