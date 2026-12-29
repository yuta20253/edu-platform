package application_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestService_FindTask(t *testing.T) {
	e := newStoreEnv(t)
	open := e.task(e.userID, nil)
	completed := e.task(e.userID, map[string]any{"status": 2, "goal_id": nil})
	service := newService(e.tx, nil)

	got, err := service.FindTask(t.Context(), open, e.userID)
	if err != nil || got.AlreadyCompleted || got.GoalID == nil || *got.GoalID != e.goalID {
		t.Errorf("FindTask() = %+v, %v", got, err)
	}
	got, err = service.FindTask(t.Context(), completed, e.userID)
	if err != nil || !got.AlreadyCompleted || got.GoalID != nil {
		t.Errorf("FindTask() = %+v, %v, want 完了で目標なし", got, err)
	}
	_, err = service.FindTask(t.Context(), open, e.otherID)
	if !errors.Is(err, application.ErrTaskNotFound) {
		t.Errorf("FindTask() error = %v, want %v", err, application.ErrTaskNotFound)
	}
}
