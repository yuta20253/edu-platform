package application_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestService_UpdateTaskStatus(t *testing.T) {
	t.Run("状態の反映", func(t *testing.T) {
		e := newStoreEnv(t)
		taskID := e.task(e.otherID, nil)
		service := newService(e.tx, nil)

		for _, status := range []application.TaskStatus{
			application.TaskStatusCompleted, application.TaskStatusInProgress,
			application.TaskStatusNotStarted,
		} {
			if err := service.UpdateTaskStatus(t.Context(), taskID, status); err != nil {
				t.Fatalf("UpdateTaskStatus() error = %v", err)
			}
			row := e.row(taskID)
			completed := status == application.TaskStatusCompleted
			if row.Status != int(status) || (row.CompletedAt != nil) != completed {
				t.Errorf("status = %d, completed_at = %v", row.Status, row.CompletedAt)
			}
		}

		err := service.UpdateTaskStatus(t.Context(), 0, application.TaskStatusCompleted)
		if !errors.Is(err, application.ErrTaskNotFound) {
			t.Errorf("error = %v, want %v", err, application.ErrTaskNotFound)
		}
	})

	t.Run("再評価を呼ばない", func(t *testing.T) {
		e := newStoreEnv(t)
		taskID := e.task(e.userID, nil)
		reevaluator := &fakeReevaluator{}

		err := newService(e.tx, reevaluator).
			UpdateTaskStatus(t.Context(), taskID, application.TaskStatusCompleted)
		if err != nil || len(reevaluator.goalIDs) != 0 {
			t.Errorf("error = %v, 再評価 = %v", err, reevaluator.goalIDs)
		}
	})
}
