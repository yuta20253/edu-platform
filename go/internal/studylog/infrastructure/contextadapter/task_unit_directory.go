// Package contextadapter は、他Contextの公開操作で study-log の依存を満たします。
package contextadapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// TaskUnitDirectory は、task-management の公開操作でタスクを参照します。
type TaskUnitDirectory struct {
	tasks *taskmanagement.Context
}

// NewTaskUnitDirectory は TaskUnitDirectory を返します。
func NewTaskUnitDirectory(tasks *taskmanagement.Context) *TaskUnitDirectory {
	return &TaskUnitDirectory{tasks: tasks}
}

// VerifyTaskUnit は、タスクが利用者のもので、単元が紐づいていることを確かめます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - unitID: 単元の識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
//   - ErrUnitNotFound: 単元が紐づいていない
func (d *TaskUnitDirectory) VerifyTaskUnit(
	ctx context.Context, taskID, unitID, userID uint,
) error {
	err := d.tasks.VerifyTaskUnit(ctx, taskID, unitID, userID)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, taskmanagement.ErrTaskNotFound):
		return application.ErrTaskNotFound
	case errors.Is(err, taskmanagement.ErrTaskUnitNotLinked):
		return application.ErrUnitNotFound
	default:
		return fmt.Errorf("タスクと単元の確認に失敗しました: %w", err)
	}
}
