package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// curriculumTaskUnitDirectory は、curriculum の TaskUnitDirectory を
// taskmanagement の公開操作で満たします。
// 両 Context が互いを import しないように、組み立て側に置きます。
type curriculumTaskUnitDirectory struct {
	taskContext *taskmanagement.Context
}

// newCurriculumTaskUnitDirectory は、curriculum に渡す TaskUnitDirectory を返します。
// taskmanagement は curriculum の後に組み立てるため、taskContext は後から設定します。
func newCurriculumTaskUnitDirectory() *curriculumTaskUnitDirectory {
	return &curriculumTaskUnitDirectory{}
}

// VerifyTaskUnit は、タスクが利用者のもので、単元が紐づいていることを確かめます。
func (d *curriculumTaskUnitDirectory) VerifyTaskUnit(
	ctx context.Context, taskID, unitID, userID uint,
) error {
	err := d.taskContext.VerifyTaskUnit(ctx, taskID, unitID, userID)
	switch {
	case err == nil:
		return nil
	case errors.Is(err, taskmanagement.ErrTaskNotFound):
		return curriculum.ErrTaskNotFound
	case errors.Is(err, taskmanagement.ErrTaskUnitNotLinked):
		return curriculum.ErrUnitNotFound
	default:
		return fmt.Errorf("タスクと単元の確認に失敗しました: %w", err)
	}
}
