package application_test

import (
	"slices"
	"testing"
)

func TestService_FindTaskUnitIDs(t *testing.T) {
	e := newStoreEnv(t)
	taskID, unitID := e.insertLinkedTask(nil)
	emptyID := e.task(e.userID, nil)
	service := newService(e.tx, nil)

	got, err := service.FindTaskUnitIDs(t.Context(), taskID)
	if err != nil || !slices.Equal(got, []uint{unitID}) {
		t.Errorf("FindTaskUnitIDs() = %v, %v, want [%d]", got, err, unitID)
	}
	got, err = service.FindTaskUnitIDs(t.Context(), emptyID)
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("FindTaskUnitIDs() = %#v, %v, want 空のスライス", got, err)
	}
	if _, err = newService(closedDB(t), nil).FindTaskUnitIDs(t.Context(), taskID); err == nil {
		t.Error("FindTaskUnitIDs() error = nil, want error")
	}
}
