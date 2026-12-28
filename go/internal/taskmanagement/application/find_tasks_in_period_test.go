package application_test

import (
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestService_FindTasksInPeriod(t *testing.T) {
	e := newStoreEnv(t)
	taskID := e.task(e.userID, map[string]any{"title": "予定", "status": 1})
	service := newService(e.tx, nil)

	got, err := service.FindTasksInPeriod(t.Context(), e.userID, date(12, 10), date(12, 10))
	if err != nil || len(got) != 1 {
		t.Fatalf("FindTasksInPeriod() = %+v, %v", got, err)
	}
	want := application.TaskSchedule{
		ID: taskID, Title: "予定", DueDate: date(12, 10), Status: "in_progress",
	}
	if got[0] != want {
		t.Errorf("FindTasksInPeriod() = %+v, want %+v", got[0], want)
	}

	got, err = service.FindTasksInPeriod(t.Context(), e.userID, date(11, 1), date(11, 30))
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("FindTasksInPeriod() = %#v, %v, want 空のスライス", got, err)
	}

	// 日本時間の0時を渡しても、境界の日がずれない
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	got, err = service.FindTasksInPeriod(t.Context(), e.userID, day, day)
	if err != nil || len(got) != 1 {
		t.Errorf("日本時間の FindTasksInPeriod() = %+v, %v, want 1件", got, err)
	}

	_, err = newService(closedDB(t), nil).FindTasksInPeriod(t.Context(), e.userID, day, day)
	if err == nil {
		t.Error("FindTasksInPeriod() error = nil, want error")
	}
}
