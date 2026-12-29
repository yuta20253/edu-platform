package contextadapter_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/contextadapter"
)

var _ application.TaskStatusUpdater = (*contextadapter.TaskStatusUpdater)(nil)

func TestTaskStatusUpdater(t *testing.T) {
	e := newEnv(t)
	updater := contextadapter.NewTaskStatusUpdater(taskContext(e))
	taskID := e.task(t, nil)
	status := func() (got int) {
		t.Helper()

		err := e.tx.Raw("SELECT status FROM tasks WHERE id = ?", taskID).Scan(&got).Error
		if err != nil {
			t.Fatalf("状態の取得に失敗しました: %v", err)
		}

		return got
	}

	for name, tt := range map[string]struct {
		progress valueobject.TaskProgress
		want     int
	}{
		"進行中": {progress: valueobject.TaskProgressInProgress, want: 1},
		"完了":  {progress: valueobject.TaskProgressCompleted, want: 2},
		"未着手": {progress: valueobject.TaskProgressNotStarted, want: 0},
	} {
		t.Run(name, func(t *testing.T) {
			if err := updater.UpdateTaskStatus(t.Context(), taskID, tt.progress); err != nil {
				t.Fatalf("UpdateTaskStatus() error = %v", err)
			}
			if got := status(); got != tt.want {
				t.Errorf("status = %d, want %d", got, tt.want)
			}
		})
	}

	err := updater.UpdateTaskStatus(t.Context(), taskID+1, valueobject.TaskProgressCompleted)
	if !errors.Is(err, domain.ErrTaskNotFound) {
		t.Errorf("存在しないタスク error = %v, want ErrTaskNotFound", err)
	}
	if err = updater.UpdateTaskStatus(t.Context(), taskID, 3); err == nil {
		t.Error("宣言していない状態 error = nil, want error")
	}
}
