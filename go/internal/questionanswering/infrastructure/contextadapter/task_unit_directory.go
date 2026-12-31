// Package contextadapter は、他Contextの公開操作で question-answering の依存を満たします。
package contextadapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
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
	return taskError(d.tasks.VerifyTaskUnit(ctx, taskID, unitID, userID))
}

// FindTask は、利用者のタスクの情報を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - application.TaskRef: タスクの情報
//   - error: 失敗の内容
//
// エラー:
//   - ErrTaskNotFound: タスクが無い
func (d *TaskUnitDirectory) FindTask(
	ctx context.Context, taskID, userID uint,
) (application.TaskRef, error) {
	task, err := d.tasks.FindTask(ctx, taskID, userID)
	if err != nil {
		return application.TaskRef{}, taskError(err)
	}

	return application.TaskRef{AlreadyCompleted: task.AlreadyCompleted, GoalID: task.GoalID}, nil
}

// FindTaskUnitIDs は、タスクに紐づく単元の識別子の集合を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//
// 戻り値:
//   - valueobject.UnitIDSet: 単元の識別子の集合
//   - error: 失敗の内容
func (d *TaskUnitDirectory) FindTaskUnitIDs(
	ctx context.Context, taskID uint,
) (valueobject.UnitIDSet, error) {
	ids, err := d.tasks.FindTaskUnitIDs(ctx, taskID)
	if err != nil {
		return nil, taskError(err)
	}

	return valueobject.NewUnitIDSet(ids), nil
}

// taskError は、task-management のエラーを本Contextのエラーにします。
//
// 引数:
//   - err: 変換するエラー
//
// 戻り値:
//   - error: 失敗の内容
func taskError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, taskmanagement.ErrTaskNotFound):
		return domain.ErrTaskNotFound
	case errors.Is(err, taskmanagement.ErrTaskUnitNotLinked):
		return domain.ErrUnitNotFound
	default:
		return fmt.Errorf("タスクの操作に失敗しました: %w", err)
	}
}
