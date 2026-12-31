package application

import (
	"context"
	"fmt"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// Create は、タスクを未着手、見積時間0で作成します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - task: 作成するタスク
//
// 戻り値:
//   - error: 失敗の内容
func (s *TaskStore) Create(ctx context.Context, task *Task) error {
	estimatedTime := 0
	task.Status = TaskStatusNotStarted
	task.EstimatedTime = &estimatedTime

	if err := gormtx.DBFromContext(ctx, s.db).Create(task).Error; err != nil {
		return fmt.Errorf("タスクの作成に失敗しました: %w", err)
	}

	return nil
}

// Update は、task の識別子のタスクを更新します。
//
// 概要:
// title・content・priority・due_date・memo を更新します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - task: 更新後の値を持つタスク
//
// 戻り値:
//   - error: 失敗の内容
func (s *TaskStore) Update(ctx context.Context, task *Task) error {
	// Select で列を指定して、memo が nil のときも NULL を書き込む
	err := gormtx.DBFromContext(ctx, s.db).Model(&Task{}).Where("id = ?", task.ID).
		Select("title", "content", "priority", "due_date", "memo").Updates(task).Error
	if err != nil {
		return fmt.Errorf("タスクの更新に失敗しました: %w", err)
	}

	return nil
}

// UpdateStatus は、タスクの status・completed_at を更新します。
//
// 概要:
// updated_at も更新します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: タスクの識別子
//   - status: 更新後の状態
//   - completedAt: 完了日時
//
// 戻り値:
//   - error: 失敗の内容
func (s *TaskStore) UpdateStatus(
	ctx context.Context, id uint, status TaskStatus, completedAt *time.Time,
) error {
	err := gormtx.DBFromContext(ctx, s.db).Model(&Task{}).Where("id = ?", id).
		Updates(map[string]any{"status": status, "completed_at": completedAt}).Error
	if err != nil {
		return fmt.Errorf("タスクの状態の更新に失敗しました: %w", err)
	}

	return nil
}
