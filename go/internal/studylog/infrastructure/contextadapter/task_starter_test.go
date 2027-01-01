package contextadapter_test

import (
	"context"
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
	"github.com/yuta20253/edu-platform/go/internal/studylog/infrastructure/contextadapter"
)

var _ application.TaskStarter = (*contextadapter.TaskStarter)(nil)

func TestTaskStarter_StartTask(t *testing.T) {
	e := newEnv(t)
	starter := contextadapter.NewTaskStarter(e.tasks())

	t.Run("未着手のタスクを進行中にする", func(t *testing.T) {
		if err := starter.StartTask(t.Context(), e.taskID); err != nil {
			t.Fatalf("StartTask() error = %v", err)
		}

		var status int
		err := e.tx.Raw("SELECT status FROM tasks WHERE id = ?", e.taskID).Scan(&status).Error
		if err != nil || status != 1 {
			t.Errorf("status = %d, %v, want 1", status, err)
		}
	})

	t.Run("失敗を返す", func(t *testing.T) {
		err := starter.StartTask(canceled(), e.taskID)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("StartTask() error = %v, want context.Canceled", err)
		}
	})
}
