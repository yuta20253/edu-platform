package main

import (
	"context"
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// taskUnitLink は、1件の単元が紐づくタスクを持つデータと、その確認のアダプタです。
type taskUnitLink struct {
	directory            *curriculumTaskUnitDirectory
	userID, taskID, unit uint
}

func newTaskUnitLink(t *testing.T) taskUnitLink {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Tasks, testdb.TaskUnits)
	tx := testdb.Begin(t, db)

	suffix := testdb.Unique(t)
	f := taskUnitLink{directory: newCurriculumTaskUnitDirectory()}
	f.directory.taskContext = taskmanagement.NewContext(tx, nil, nil, nil)
	f.userID = testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": "unit" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
	goal := testdb.Insert(t, tx, testdb.Goals, map[string]any{"user_id": f.userID, "title": "目標"})
	f.taskID = testdb.Insert(t, tx, testdb.Tasks, map[string]any{
		"user_id": f.userID, "goal_id": goal, "title": "タスク", "content": "内容",
	})
	course := testdb.Insert(t, tx, testdb.Courses, map[string]any{"level_name": "標準"})
	f.unit = testdb.Insert(t, tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "方程式"})
	testdb.Insert(t, tx, testdb.TaskUnits, map[string]any{"task_id": f.taskID, "unit_id": f.unit})

	return f
}

func TestCurriculumTaskUnitDirectory(t *testing.T) {
	t.Run("成功", testVerifyTaskUnitSuccess)
	t.Run("タスクが無い", testVerifyTaskUnitNoTask)
	t.Run("単元が紐づかない", testVerifyTaskUnitNotLinked)
	t.Run("エラー型を漏らさない", testVerifyTaskUnitHidesErrors)
}

func testVerifyTaskUnitSuccess(t *testing.T) {
	f := newTaskUnitLink(t)

	if err := f.directory.VerifyTaskUnit(t.Context(), f.taskID, f.unit, f.userID); err != nil {
		t.Errorf("VerifyTaskUnit() error = %v, want nil", err)
	}
}

func testVerifyTaskUnitNoTask(t *testing.T) {
	f := newTaskUnitLink(t)

	for label, ids := range map[string][2]uint{
		"存在しないタスク":  {0, f.userID},
		"他の利用者のタスク": {f.taskID, 0},
	} {
		err := f.directory.VerifyTaskUnit(t.Context(), ids[0], f.unit, ids[1])
		if !errors.Is(err, curriculum.ErrTaskNotFound) {
			t.Errorf("%s: VerifyTaskUnit() error = %v, want %v",
				label, err, curriculum.ErrTaskNotFound)
		}
	}
}

func testVerifyTaskUnitNotLinked(t *testing.T) {
	f := newTaskUnitLink(t)

	err := f.directory.VerifyTaskUnit(t.Context(), f.taskID, 0, f.userID)
	if !errors.Is(err, curriculum.ErrUnitNotFound) {
		t.Errorf("VerifyTaskUnit() error = %v, want %v", err, curriculum.ErrUnitNotFound)
	}
}

func testVerifyTaskUnitHidesErrors(t *testing.T) {
	f := newTaskUnitLink(t)

	noTask := f.directory.VerifyTaskUnit(t.Context(), 0, f.unit, f.userID)
	notLinked := f.directory.VerifyTaskUnit(t.Context(), f.taskID, 0, f.userID)
	for _, err := range []error{noTask, notLinked} {
		if errors.Is(err, taskmanagement.ErrTaskNotFound) ||
			errors.Is(err, taskmanagement.ErrTaskUnitNotLinked) {
			t.Errorf("error = %v, want task-management のエラーを含まない", err)
		}
	}

	// それ以外の失敗は、不存在にせず原因を辿れる形で返す
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	err := f.directory.VerifyTaskUnit(canceled, f.taskID, f.unit, f.userID)
	if !errors.Is(err, context.Canceled) || errors.Is(err, curriculum.ErrTaskNotFound) ||
		errors.Is(err, curriculum.ErrUnitNotFound) {
		t.Errorf("VerifyTaskUnit() error = %v, want %v", err, context.Canceled)
	}
}
