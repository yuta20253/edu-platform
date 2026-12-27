package application_test

import (
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

func TestFindTaskStatusesByGoalID(t *testing.T) {
	db := openTaskDB(t)
	tx := testdb.Begin(t, db)
	userID := insertUser(t, tx)
	goalID := insertGoal(t, tx, userID)
	emptyGoalID := insertGoal(t, tx, userID)
	insertTask(t, tx, userID, goalID, application.TaskStatusNotStarted, false)
	insertTask(t, tx, userID, goalID, application.TaskStatusCompleted, false)
	insertTask(t, tx, userID, goalID, application.TaskStatusCompleted, false)
	service := application.NewService(application.NewTaskStore(tx))

	t.Run("状態の名前をタスクごとに返す", func(t *testing.T) {
		got, err := service.FindTaskStatusesByGoalID(t.Context(), goalID, false)
		if err != nil {
			t.Fatalf("FindTaskStatusesByGoalID() error = %v", err)
		}
		slices.Sort(got)

		want := []string{"completed", "completed", "not_started"}
		if !slices.Equal(got, want) {
			t.Errorf("FindTaskStatusesByGoalID() = %v, want %v", got, want)
		}
	})

	t.Run("該当が無ければ空のスライス", func(t *testing.T) {
		got, err := service.FindTaskStatusesByGoalID(t.Context(), emptyGoalID, true)
		if err != nil {
			t.Fatalf("FindTaskStatusesByGoalID() error = %v", err)
		}
		if got == nil || len(got) != 0 {
			t.Errorf("FindTaskStatusesByGoalID() = %#v, want 空のスライス", got)
		}
	})

	t.Run("取得の失敗を返す", func(t *testing.T) {
		closed := openTaskDB(t)
		sqlDB, err := closed.DB()
		if err != nil {
			t.Fatalf("接続の取得に失敗しました: %v", err)
		}
		if err = sqlDB.Close(); err != nil {
			t.Fatalf("接続を閉じられませんでした: %v", err)
		}

		failing := application.NewService(application.NewTaskStore(closed))
		if _, err = failing.FindTaskStatusesByGoalID(t.Context(), goalID, false); err == nil {
			t.Error("FindTaskStatusesByGoalID() error = nil, want error")
		}
	})
}
