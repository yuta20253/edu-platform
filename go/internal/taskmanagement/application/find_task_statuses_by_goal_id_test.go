package application_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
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
	insertTask(t, tx, userID, goalID, application.TaskStatusInProgress, true)
	otherGoalID := insertGoal(t, tx, userID)
	insertTask(t, tx, userID, otherGoalID, application.TaskStatusInProgress, false)
	service := newService(tx, nil)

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

		failing := newService(closed, nil)
		if _, err = failing.FindTaskStatusesByGoalID(t.Context(), goalID, false); err == nil {
			t.Error("FindTaskStatusesByGoalID() error = nil, want error")
		}
	})

	t.Run("呼び出し側のトランザクションの接続で読む", assertStatusesReadInTransaction)
	t.Run("排他ロックする", assertStatusesLocked)
}

func assertStatusesReadInTransaction(t *testing.T) {
	db := openTaskDB(t)
	goalID, taskID := committedTask(t, db)
	rollback := errors.New("取り消し")

	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, tx *gorm.DB) error {
		// コミット前の更新は、同じ接続からだけ見える
		if err := tx.Exec("UPDATE tasks SET status = 2 WHERE id = ?", taskID).Error; err != nil {
			return err
		}
		got, err := newService(db, nil).FindTaskStatusesByGoalID(ctx, goalID, false)
		if err != nil || !slices.Equal(got, []string{"completed"}) {
			t.Errorf("FindTaskStatusesByGoalID() = %v, %v, want [completed]", got, err)
		}

		return rollback
	})
	if !errors.Is(err, rollback) {
		t.Fatalf("RunInTx() error = %v", err)
	}
}

func assertStatusesLocked(t *testing.T) {
	db := openTaskDB(t)
	goalID, taskID := committedTask(t, db)

	var updateErr error
	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, _ *gorm.DB) error {
		_, err := newService(db, nil).FindTaskStatusesByGoalID(ctx, goalID, true)
		if err != nil {
			return err
		}
		updateErr = updateStatusFromOtherConnection(t, taskID)

		return nil
	})
	if err != nil {
		t.Fatalf("RunInTx() error = %v", err)
	}

	var mysqlErr *mysql.MySQLError
	if !errors.As(updateErr, &mysqlErr) || mysqlErr.Number != mysqlLockWaitTimeout {
		t.Errorf("別接続の更新 error = %v, want ロック待ちのタイムアウト", updateErr)
	}
}
