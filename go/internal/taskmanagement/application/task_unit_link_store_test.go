package application_test

import (
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func requireLinks(
	t *testing.T, store *application.TaskUnitLinkStore, taskID uint, want ...uint,
) {
	t.Helper()

	got, err := store.FindUnitIDsByTaskID(t.Context(), taskID)
	if err != nil {
		t.Fatalf("FindUnitIDsByTaskID() error = %v", err)
	}
	if got == nil || !slices.Equal(got.Slice(), want) {
		t.Errorf("FindUnitIDsByTaskID() = %v, want %v", got, want)
	}
}

func TestTaskUnitLinkStore_Add(t *testing.T) {
	e := newStoreEnv(t)
	taskID := e.task(e.userID, nil)
	unit1, unit2 := insertUnit(t, e.tx), insertUnit(t, e.tx)
	store := application.NewTaskUnitLinkStore(e.tx)

	err := store.Add(t.Context(), taskID, application.NewUnitIDSet([]uint{unit1, unit2}))
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	requireLinks(t, store, taskID, unit1, unit2)

	t.Run("空の集合", func(t *testing.T) {
		// 閉じた接続を使い、問い合わせないことを確かめる
		closed := application.NewTaskUnitLinkStore(closedDB(t))
		if err := closed.Add(t.Context(), taskID, application.UnitIDSet{}); err != nil {
			t.Errorf("Add() error = %v, want nil", err)
		}
		if err := closed.Remove(t.Context(), taskID, nil); err != nil {
			t.Errorf("Remove() error = %v, want nil", err)
		}
	})

	t.Run("接続に失敗するとエラー", func(t *testing.T) {
		closed := application.NewTaskUnitLinkStore(closedDB(t))
		ids := application.NewUnitIDSet([]uint{unit1})
		if err := closed.Add(t.Context(), taskID, ids); err == nil {
			t.Error("Add() error = nil, want error")
		}
		if err := closed.Remove(t.Context(), taskID, ids); err == nil {
			t.Error("Remove() error = nil, want error")
		}
		if _, err := closed.FindUnitIDsByTaskID(t.Context(), taskID); err == nil {
			t.Error("FindUnitIDsByTaskID() error = nil, want error")
		}
	})
}

func TestTaskUnitLinkStore_Remove(t *testing.T) {
	e := newStoreEnv(t)
	taskID, otherTaskID := e.task(e.userID, nil), e.task(e.userID, nil)
	unit1, unit2 := insertUnit(t, e.tx), insertUnit(t, e.tx)
	link(t, e.tx, taskID, unit1, unit2)
	link(t, e.tx, otherTaskID, unit1)
	store := application.NewTaskUnitLinkStore(e.tx)

	err := store.Remove(t.Context(), taskID, application.NewUnitIDSet([]uint{unit1}))
	if err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	requireLinks(t, store, taskID, unit2)
	requireLinks(t, store, otherTaskID, unit1)
}

func TestTaskUnitLinkStore_FindUnitIDsByTaskID(t *testing.T) {
	e := newStoreEnv(t)
	taskID, emptyID := e.task(e.userID, nil), e.task(e.userID, nil)
	unitID := insertUnit(t, e.tx)
	link(t, e.tx, taskID, unitID)
	store := application.NewTaskUnitLinkStore(e.tx)

	requireLinks(t, store, taskID, unitID)
	requireLinks(t, store, emptyID)
}
