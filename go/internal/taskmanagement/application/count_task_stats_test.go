package application_test

import (
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func requireStats(t *testing.T, got application.TaskCountStats, err error, total, done int64) {
	t.Helper()

	want := application.TaskCountStats{Total: total, Completed: done}
	if err != nil || got != want {
		t.Errorf("集計 = %+v, %v, want %+v", got, err, want)
	}
}

func TestService_CountTasks(t *testing.T) {
	e := newStoreEnv(t)
	e.task(e.userID, map[string]any{"status": 2})
	e.task(e.userID, map[string]any{"due_date": nil})
	e.task(e.userID, map[string]any{"due_date": "2027-02-01"})
	e.task(e.otherID, map[string]any{"status": 2})
	service := newService(e.tx, nil)

	got, err := service.CountTasks(t.Context(), e.userID)
	requireStats(t, got, err, 3, 1)

	got, err = service.CountTasksByDueDate(t.Context(), e.userID, date(12, 1), date(12, 31))
	requireStats(t, got, err, 1, 1)

	got, err = service.CountTasksForUsers(t.Context(), []uint{e.userID, e.otherID})
	requireStats(t, got, err, 4, 2)

	// 空の場合は問い合わせないため、閉じた接続でも成功する
	closed := newService(closedDB(t), nil)
	for _, ids := range [][]uint{nil, {}} {
		got, err = closed.CountTasksForUsers(t.Context(), ids)
		requireStats(t, got, err, 0, 0)
	}
}

func TestService_CountTasksByDueDate(t *testing.T) {
	t.Run("日本時間の境界", func(t *testing.T) {
		e := newStoreEnv(t)
		for _, dueDate := range []string{"2026-11-30", "2026-12-01", "2026-12-31", "2027-01-01"} {
			e.task(e.userID, map[string]any{"due_date": dueDate})
		}
		jst := time.FixedZone("JST", 9*60*60)

		got, err := newService(e.tx, nil).CountTasksByDueDate(t.Context(), e.userID,
			time.Date(2026, 12, 1, 0, 0, 0, 0, jst), time.Date(2026, 12, 31, 0, 0, 0, 0, jst))
		requireStats(t, got, err, 2, 0)
	})
}
