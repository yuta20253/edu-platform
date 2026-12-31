package main

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// taskStartedUnitDirectory は、taskmanagement の StartedUnitDirectory を
// questionanswering の公開操作で満たします。
type taskStartedUnitDirectory struct {
	questionAnsweringContext *questionanswering.Context
}

var _ taskmanagement.StartedUnitDirectory = (*taskStartedUnitDirectory)(nil)

// newTaskStartedUnitDirectory は、taskmanagement に渡す StartedUnitDirectory を返します。
// questionanswering は taskmanagement を使うため、組み立てたあとに
// questionAnsweringContext を差し込みます。
func newTaskStartedUnitDirectory() *taskStartedUnitDirectory {
	return &taskStartedUnitDirectory{}
}

// FindStartedUnitIDsByTaskID は、利用者がタスクで学習を開始した単元を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - taskmanagement.UnitIDSet: 単元の識別子の集合
//   - error: 失敗の内容
func (d *taskStartedUnitDirectory) FindStartedUnitIDsByTaskID(
	ctx context.Context, taskID, userID uint,
) (taskmanagement.UnitIDSet, error) {
	ids, err := d.questionAnsweringContext.FindStartedUnitIDs(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}

	return taskmanagement.NewUnitIDSet(ids), nil
}
