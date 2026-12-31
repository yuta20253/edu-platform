package application

import "context"

// UpdateTaskStatus は、タスクの状態を指定の状態にします。
//
// 概要:
// 目標の状態は再評価しません。所有者では絞り込まないため、認可は呼び出し側が行います。
// 呼び出し側のトランザクションがある場合は、それに参加します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - status: 指定の状態
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
func (s *Service) UpdateTaskStatus(ctx context.Context, taskID uint, status TaskStatus) error {
	task, err := s.tasks.FindByID(ctx, taskID)
	if err != nil {
		return err
	}
	task.ApplyStatus(status)

	return s.tasks.UpdateStatus(ctx, taskID, task.Status, task.CompletedAt)
}
