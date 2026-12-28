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

// newTaskStartedUnitDirectory は、taskmanagement に渡す StartedUnitDirectory を返します。
func newTaskStartedUnitDirectory(
	questionAnsweringContext *questionanswering.Context,
) taskmanagement.StartedUnitDirectory {
	return taskStartedUnitDirectory{questionAnsweringContext: questionAnsweringContext}
}

// FindStartedUnitIDsByTaskID は、利用者がタスクで学習を開始した単元を返します。
func (d taskStartedUnitDirectory) FindStartedUnitIDsByTaskID(
	ctx context.Context, taskID, userID uint,
) (taskmanagement.UnitIDSet, error) {
	ids, err := d.questionAnsweringContext.FindStartedUnitIDs(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}

	return taskmanagement.NewUnitIDSet(ids), nil
}
