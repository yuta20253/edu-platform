package application

import (
	"context"
	"fmt"
)

// StartTask は、未着手のタスクを進行中にして目標の状態を再評価し、タスクの状態を返します。
// 未着手でないタスクは変更しません。所有者では絞り込まないため、認可は呼び出し側が行います。
// 呼び出し側のトランザクションがある場合は、それに参加します。
func (s *Service) StartTask(ctx context.Context, taskID uint) (TaskStatus, error) {
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return 0, err
	}
	if !task.IsNotStarted() {
		return task.Status, nil
	}

	task.ApplyStatus(TaskStatusInProgress)
	if err = s.tasks.UpdateStatus(ctx, taskID, task.Status, task.CompletedAt); err != nil {
		return 0, err
	}
	if err = s.reevaluator.ReevaluateGoalStatus(ctx, task.GoalID); err != nil {
		return 0, fmt.Errorf("目標の状態の再評価に失敗しました: %w", err)
	}

	return task.Status, nil
}
