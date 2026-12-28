package application_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

// mysqlLockWaitTimeout は、MySQL の行ロック待ちのタイムアウトのエラー番号です。
const mysqlLockWaitTimeout = 1205

// openTaskDB は、タスクのテーブルを用意した接続を返します。
func openTaskDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Tasks)

	return db
}

func insertUser(t *testing.T, tx *gorm.DB) uint {
	t.Helper()

	suffix := testdb.Unique(t)

	return testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": "task" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
}

func insertGoal(t *testing.T, tx *gorm.DB, userID uint) uint {
	t.Helper()

	return testdb.Insert(t, tx, testdb.Goals, map[string]any{"user_id": userID, "title": "目標"})
}

func insertTask(
	t *testing.T, tx *gorm.DB, userID, goalID uint, status application.TaskStatus, deleted bool,
) uint {
	t.Helper()

	values := map[string]any{
		"user_id": userID, "goal_id": goalID, "title": "タスク", "content": "内容",
		"status": int(status),
	}
	if deleted {
		values["deleted_at"] = time.Now().UTC()
	}

	return testdb.Insert(t, tx, testdb.Tasks, values)
}

// committedTask は、別の接続から見えるようにコミットした目標とタスクを作り、テストの終了時に削除します。
func committedTask(t *testing.T, db *gorm.DB) (goalID, taskID uint) {
	t.Helper()

	var userID uint
	err := db.Transaction(func(tx *gorm.DB) error {
		userID = insertUser(t, tx)
		goalID = insertGoal(t, tx, userID)
		taskID = insertTask(t, tx, userID, goalID, application.TaskStatusNotStarted, false)

		return nil
	})
	if err != nil {
		t.Fatalf("テストデータの作成に失敗しました: %v", err)
	}

	t.Cleanup(func() {
		for _, q := range []struct {
			sql string
			id  uint
		}{
			{"DELETE FROM tasks WHERE id = ?", taskID},
			{"DELETE FROM goals WHERE id = ?", goalID},
			{"DELETE FROM users WHERE id = ?", userID},
		} {
			if err := db.Exec(q.sql, q.id).Error; err != nil {
				t.Errorf("テストデータの削除に失敗しました: %v", err)
			}
		}
	})

	return goalID, taskID
}

// updateStatusFromOtherConnection は、別の接続でタスクの状態を更新し、そのエラーを返します。
// ロック待ちは1秒で打ち切ります。
func updateStatusFromOtherConnection(t *testing.T, taskID uint) error {
	t.Helper()

	var updateErr error
	err := testdb.Open(t).Connection(func(conn *gorm.DB) error {
		if err := conn.Exec("SET SESSION innodb_lock_wait_timeout = 1").Error; err != nil {
			return err
		}
		updateErr = conn.Exec("UPDATE tasks SET status = 1 WHERE id = ?", taskID).Error

		return nil
	})
	if err != nil {
		t.Fatalf("別の接続の準備に失敗しました: %v", err)
	}

	return updateErr
}

func TestTaskStore_FindStatusesByGoalID(t *testing.T) {
	t.Run("指定した目標の状態だけを返す", assertFindStatusesOfGoal)
	t.Run("ロックすると別接続の更新が待たされる", assertFindStatusesLocks)
	t.Run("ロックしなければ別接続の更新は待たされない", assertFindStatusesDoesNotLock)
	t.Run("接続に失敗するとエラー", assertFindStatusesFails)
}

func assertFindStatusesOfGoal(t *testing.T) {
	db := openTaskDB(t)
	tx := testdb.Begin(t, db)
	userID := insertUser(t, tx)
	goalID := insertGoal(t, tx, userID)
	otherGoalID := insertGoal(t, tx, userID)
	insertTask(t, tx, userID, goalID, application.TaskStatusNotStarted, false)
	insertTask(t, tx, userID, goalID, application.TaskStatusCompleted, false)
	insertTask(t, tx, userID, goalID, application.TaskStatusInProgress, true)
	insertTask(t, tx, userID, otherGoalID, application.TaskStatusInProgress, false)

	got, err := application.NewTaskStore(tx).FindStatusesByGoalID(t.Context(), goalID, false)
	if err != nil {
		t.Fatalf("FindStatusesByGoalID() error = %v", err)
	}
	slices.Sort(got)

	want := []application.TaskStatus{
		application.TaskStatusNotStarted, application.TaskStatusCompleted,
	}
	if !slices.Equal(got, want) {
		t.Errorf("FindStatusesByGoalID() = %v, want %v", got, want)
	}
}

// findStatusesThenUpdate は、トランザクションの中で状態を読んだ後に、別の接続で更新します。
func findStatusesThenUpdate(t *testing.T, forUpdate bool) error {
	t.Helper()

	db := openTaskDB(t)
	goalID, taskID := committedTask(t, db)
	store := application.NewTaskStore(db)

	var updateErr error
	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, _ *gorm.DB) error {
		if _, err := store.FindStatusesByGoalID(ctx, goalID, forUpdate); err != nil {
			return err
		}
		updateErr = updateStatusFromOtherConnection(t, taskID)

		return nil
	})
	if err != nil {
		t.Fatalf("RunInTx() error = %v", err)
	}

	return updateErr
}

func assertFindStatusesLocks(t *testing.T) {
	err := findStatusesThenUpdate(t, true)

	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != mysqlLockWaitTimeout {
		t.Errorf("別接続の更新 error = %v, want ロック待ちのタイムアウト", err)
	}
}

func assertFindStatusesDoesNotLock(t *testing.T) {
	if err := findStatusesThenUpdate(t, false); err != nil {
		t.Errorf("別接続の更新 error = %v, want nil", err)
	}
}

func assertFindStatusesFails(t *testing.T) {
	db := openTaskDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("接続の取得に失敗しました: %v", err)
	}
	if err = sqlDB.Close(); err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}

	if _, err = application.NewTaskStore(db).FindStatusesByGoalID(t.Context(), 1, false); err == nil {
		t.Error("FindStatusesByGoalID() error = nil, want error")
	}
}
