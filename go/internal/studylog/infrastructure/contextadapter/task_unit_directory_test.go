package contextadapter_test

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
	"github.com/yuta20253/edu-platform/go/internal/studylog/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

var _ application.TaskUnitDirectory = (*contextadapter.TaskUnitDirectory)(nil)

// env は、単元を紐づけたタスクを持つテスト用のトランザクションです。
type env struct {
	tx                              *gorm.DB
	userID, taskID, unitID, otherID uint
}

func newEnv(t *testing.T) env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.TaskUnits)
	e := env{tx: testdb.Begin(t, db)}
	suffix := testdb.Unique(t)
	e.userID = testdb.Insert(t, e.tx, testdb.Users, map[string]any{
		"email": "studylogadapter" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
	goalID := testdb.Insert(t, e.tx, testdb.Goals,
		map[string]any{"user_id": e.userID, "title": "目標"})
	e.taskID = testdb.Insert(t, e.tx, testdb.Tasks, map[string]any{
		"user_id": e.userID, "goal_id": goalID, "title": "タスク", "content": "内容",
	})
	subject := testdb.Insert(t, e.tx, testdb.Subjects, map[string]any{"name": "教科" + suffix})
	course := testdb.Insert(t, e.tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	unit := map[string]any{"course_id": course, "unit_name": "単元"}
	e.unitID = testdb.Insert(t, e.tx, testdb.Units, unit)
	e.otherID = testdb.Insert(t, e.tx, testdb.Units, unit)
	testdb.Insert(t, e.tx, testdb.TaskUnits,
		map[string]any{"task_id": e.taskID, "unit_id": e.unitID})

	return e
}

// startedTasks は、目標のタスクがすべて進行中だと返す goalmanagement.TaskDirectory です。
type startedTasks struct{}

func (startedTasks) FindTaskStatusesByGoalID(
	context.Context, uint, bool,
) (goalmanagement.TaskStatusSet, error) {
	return goalmanagement.TaskStatusSet{"in_progress"}, nil
}

func (e env) tasks() *taskmanagement.Context {
	goals := goalmanagement.NewContext(e.tx, startedTasks{}, nil)

	return taskmanagement.NewContext(e.tx, goals, nil, nil)
}

func canceled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

func TestTaskUnitDirectory_VerifyTaskUnit(t *testing.T) {
	e := newEnv(t)
	directory := contextadapter.NewTaskUnitDirectory(e.tasks())
	tests := []struct {
		name                   string
		taskID, unitID, userID uint
		wantErr                error
	}{
		{"紐づきを確認できる", e.taskID, e.unitID, e.userID, nil},
		{"他の利用者のタスク", e.taskID, e.unitID, e.userID + 1, application.ErrTaskNotFound},
		{"存在しないタスク", 0, e.unitID, e.userID, application.ErrTaskNotFound},
		{"紐づかない単元", e.taskID, e.otherID, e.userID, application.ErrUnitNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := directory.VerifyTaskUnit(t.Context(), tt.taskID, tt.unitID, tt.userID)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("VerifyTaskUnit() error = %v, want %v", err, tt.wantErr)
			}
		})
	}

	t.Run("その他の失敗を返す", func(t *testing.T) {
		err := directory.VerifyTaskUnit(canceled(), e.taskID, e.unitID, e.userID)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("VerifyTaskUnit() error = %v, want context.Canceled", err)
		}
	})
}
