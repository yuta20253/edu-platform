package contextadapter_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

var _ application.TaskUnitDirectory = (*contextadapter.TaskUnitDirectory)(nil)

// env は、利用者と単元を持つテスト用のトランザクションです。
type env struct {
	tx             *gorm.DB
	userID, unitID uint
	courseID       uint
}

func newEnv(t *testing.T) env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db,
		testdb.TaskUnits, testdb.QuestionChoices, testdb.QuestionHints)
	e := env{tx: testdb.Begin(t, db)}
	suffix := testdb.Unique(t)
	e.userID = e.insert(t, testdb.Users, map[string]any{
		"email": "directory" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
	subject := e.insert(t, testdb.Subjects, map[string]any{"name": "教科" + suffix})
	e.courseID = e.insert(t, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	e.unitID = e.unit(t)

	return e
}

func (e env) insert(t *testing.T, table testdb.Table, values map[string]any) uint {
	t.Helper()

	return testdb.Insert(t, e.tx, table, values)
}

func (e env) unit(t *testing.T) uint {
	t.Helper()

	return e.insert(t, testdb.Units,
		map[string]any{"course_id": e.courseID, "unit_name": "単元"})
}

func (e env) task(t *testing.T, extra map[string]any) uint {
	t.Helper()

	values := map[string]any{"user_id": e.userID, "title": "タスク", "content": "内容"}
	for k, v := range extra {
		values[k] = v
	}

	return e.insert(t, testdb.Tasks, values)
}

func canceled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

func taskContext(e env) *taskmanagement.Context {
	return taskmanagement.NewContext(e.tx, nil, nil, nil)
}

func TestTaskUnitDirectory(t *testing.T) {
	e := newEnv(t)
	directory := contextadapter.NewTaskUnitDirectory(taskContext(e))
	goalID := e.insert(t, testdb.Goals, map[string]any{"user_id": e.userID, "title": "目標"})
	taskID := e.task(t, map[string]any{"goal_id": goalID, "status": 2})
	plain := e.task(t, nil)
	e.insert(t, testdb.TaskUnits, map[string]any{"task_id": taskID, "unit_id": e.unitID})
	other := e.unit(t)

	t.Run("紐づきを確認する", func(t *testing.T) {
		err := directory.VerifyTaskUnit(t.Context(), taskID, e.unitID, e.userID)
		if err != nil {
			t.Errorf("VerifyTaskUnit() error = %v", err)
		}
	})

	t.Run("相手のエラーを変換する", func(t *testing.T) {
		err := directory.VerifyTaskUnit(t.Context(), taskID, e.unitID, e.userID+1)
		if !errors.Is(err, domain.ErrTaskNotFound) {
			t.Errorf("他人のタスク error = %v, want ErrTaskNotFound", err)
		}
		err = directory.VerifyTaskUnit(t.Context(), taskID, other, e.userID)
		if !errors.Is(err, domain.ErrUnitNotFound) {
			t.Errorf("紐づかない単元 error = %v, want ErrUnitNotFound", err)
		}
		_, err = directory.FindTask(t.Context(), taskID, e.userID+1)
		if !errors.Is(err, domain.ErrTaskNotFound) {
			t.Errorf("FindTask() error = %v, want ErrTaskNotFound", err)
		}
	})

	t.Run("タスクの参照を変換する", func(t *testing.T) {
		got, err := directory.FindTask(t.Context(), taskID, e.userID)
		if err != nil || !got.AlreadyCompleted || got.GoalID == nil || *got.GoalID != goalID {
			t.Errorf("FindTask() = %+v, %v", got, err)
		}
		got, err = directory.FindTask(t.Context(), plain, e.userID)
		if err != nil || got != (application.TaskRef{}) {
			t.Errorf("目標の無いタスク FindTask() = %+v, %v", got, err)
		}
	})

	t.Run("単元の識別子を集合にする", func(t *testing.T) {
		got, err := directory.FindTaskUnitIDs(t.Context(), taskID)
		if err != nil || !slices.Equal(got.Slice(), []uint{e.unitID}) {
			t.Errorf("FindTaskUnitIDs() = %v, %v", got, err)
		}
	})

	t.Run("その他の失敗を返す", func(t *testing.T) {
		err := directory.VerifyTaskUnit(canceled(), taskID, e.unitID, e.userID)
		if err == nil || errors.Is(err, domain.ErrTaskNotFound) {
			t.Errorf("VerifyTaskUnit() error = %v", err)
		}
		if _, err = directory.FindTask(canceled(), taskID, e.userID); err == nil {
			t.Error("FindTask() error = nil, want error")
		}
		if _, err = directory.FindTaskUnitIDs(canceled(), taskID); err == nil {
			t.Error("FindTaskUnitIDs() error = nil, want error")
		}
	})
}
