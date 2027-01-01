package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// TaskStarter は、task-management の公開操作でタスクを着手にします。
type TaskStarter struct {
	tasks *taskmanagement.Context
}

// NewTaskStarter は TaskStarter を返します。
func NewTaskStarter(tasks *taskmanagement.Context) *TaskStarter {
	return &TaskStarter{tasks: tasks}
}

// StartTask は、未着手のタスクを進行中にして、目標の状態を再評価します。
//
// 概要:
// ctx のトランザクションに参加します。未着手でないタスクは変更しません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//
// 戻り値:
//   - error: 失敗の内容
func (s *TaskStarter) StartTask(ctx context.Context, taskID uint) error {
	if _, err := s.tasks.StartTask(ctx, taskID); err != nil {
		return fmt.Errorf("タスクの着手に失敗しました: %w", err)
	}

	return nil
}
