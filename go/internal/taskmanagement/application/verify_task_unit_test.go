package application_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestService_VerifyTaskUnit(t *testing.T) {
	e := newStoreEnv(t)
	taskID, unitID := e.insertLinkedTask(nil)
	deletedID, deletedUnitID := e.insertLinkedTask(deletedNow())
	service := newService(e.tx, nil)

	tests := []struct {
		name    string
		taskID  uint
		unitID  uint
		userID  uint
		wantErr error
	}{
		{name: "本人のタスクと紐づく単元", taskID: taskID, unitID: unitID, userID: e.userID},
		{name: "他の生徒", taskID: taskID, unitID: unitID, userID: e.otherID,
			wantErr: application.ErrTaskNotFound},
		{name: "論理削除済み", taskID: deletedID, unitID: deletedUnitID, userID: e.userID,
			wantErr: application.ErrTaskNotFound},
		{name: "紐づかない単元", taskID: taskID, unitID: deletedUnitID, userID: e.userID,
			wantErr: application.ErrTaskUnitNotLinked},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.VerifyTaskUnit(t.Context(), tt.taskID, tt.unitID, tt.userID)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("VerifyTaskUnit() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
