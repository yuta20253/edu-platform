package application

import (
	"context"
	"fmt"
)

// StartTask は、未着手のタスクを進行中にして目標の状態を再評価し、タスクの状態を返します。
//
// 概要:
// 未着手でないタスクは変更しません。所有者では絞り込まないため、認可は呼び出し側が行います。
// 更新と再評価は1つのトランザクションで行います。
// 呼び出し側のトランザクションがある場合は、それに参加します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//
// 戻り値:
//   - TaskStatus: タスクの状態
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
func (s *Service) StartTask(ctx context.Context, taskID uint) (TaskStatus, error) {
	var status TaskStatus
	err := s.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var err error
		status, err = s.start(ctx, taskID)

		return err
	})
	if err != nil {
		return 0, err
	}

	return status, nil
}

func (s *Service) start(ctx context.Context, taskID uint) (TaskStatus, error) {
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
