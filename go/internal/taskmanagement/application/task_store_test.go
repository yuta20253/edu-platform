package application_test

import (
	"context"
	"errors"
	"maps"
	"math"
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
	testdb.CreateTables(t, db, testdb.TaskUnits)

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

// storeEnv は、ロールバックするトランザクションと、2人の生徒を持つ Store のテストの環境です。
type storeEnv struct {
	t       *testing.T
	tx      *gorm.DB
	store   *application.TaskStore
	userID  uint
	otherID uint
	goalID  uint
}

func newStoreEnv(t *testing.T) storeEnv {
	t.Helper()

	tx := testdb.Begin(t, openTaskDB(t))
	userID, otherID := insertUser(t, tx), insertUser(t, tx)

	return storeEnv{
		t: t, tx: tx, store: application.NewTaskStore(tx),
		userID: userID, otherID: otherID, goalID: insertGoal(t, tx, userID),
	}
}

// task は、userID のタスクを作ります。values の列は既定値を上書きします。
func (e storeEnv) task(userID uint, values map[string]any) uint {
	e.t.Helper()

	row := map[string]any{
		"user_id": userID, "goal_id": e.goalID, "title": "タスク", "content": "内容",
		"due_date": "2026-12-10",
	}
	for k, v := range values {
		row[k] = v
	}

	return testdb.Insert(e.t, e.tx, testdb.Tasks, row)
}

// insertUnit は、単元を作ります。
func insertUnit(t *testing.T, tx *gorm.DB) uint {
	t.Helper()

	subject := testdb.Insert(t, tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})

	return testdb.Insert(t, tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "単元"})
}

func link(t *testing.T, tx *gorm.DB, taskID uint, unitIDs ...uint) {
	t.Helper()

	for _, unitID := range unitIDs {
		testdb.Insert(t, tx, testdb.TaskUnits,
			map[string]any{"task_id": taskID, "unit_id": unitID})
	}
}

func deletedNow() map[string]any { return map[string]any{"deleted_at": time.Now().UTC()} }

func date(month time.Month, day int) time.Time {
	return time.Date(2026, month, day, 0, 0, 0, 0, time.UTC)
}

func TestTaskStore_FindByUserIDAndDueDateRange(t *testing.T) {
	e := newStoreEnv(t)
	first := e.task(e.userID, map[string]any{"due_date": "2026-12-01"})
	last := e.task(e.userID, map[string]any{
		"due_date": "2026-12-31", "status": int(application.TaskStatusCompleted),
	})
	e.task(e.userID, map[string]any{"due_date": "2026-11-30"})
	e.task(e.userID, map[string]any{"due_date": "2027-01-01"})
	e.task(e.userID, map[string]any{"due_date": nil})
	e.task(e.otherID, nil)
	e.task(e.userID, deletedNow())

	got, err := e.store.FindByUserIDAndDueDateRange(
		t.Context(), e.userID, date(12, 1), date(12, 31))
	if err != nil {
		t.Fatalf("FindByUserIDAndDueDateRange() error = %v", err)
	}
	ids := []uint{}
	for _, task := range got {
		ids = append(ids, task.ID)
	}
	slices.Sort(ids)
	if want := []uint{first, last}; !slices.Equal(ids, want) {
		t.Errorf("FindByUserIDAndDueDateRange() = %v, want %v", ids, want)
	}
}

func TestTaskStore_CountStats(t *testing.T) {
	e := newStoreEnv(t)
	completed := int(application.TaskStatusCompleted)
	e.task(e.userID, map[string]any{"due_date": "2026-12-01", "status": completed})
	e.task(e.userID, map[string]any{"due_date": "2026-12-31", "status": 1})
	e.task(e.userID, map[string]any{"due_date": nil})
	e.task(e.otherID, map[string]any{"status": completed})
	e.task(e.userID, map[string]any{"status": completed, "deleted_at": time.Now().UTC()})
	from, to := date(12, 1), date(12, 31)

	tests := []struct {
		name string
		cond application.TaskCountCondition
		want application.TaskCountStats
	}{
		{name: "利用者だけ", cond: application.TaskCountCondition{UserID: &e.userID},
			want: application.TaskCountStats{Total: 3, Completed: 1}},
		{name: "期限日の範囲", cond: application.TaskCountCondition{
			UserID: &e.userID, DueDateFrom: &from, DueDateTo: &to,
		}, want: application.TaskCountStats{Total: 2, Completed: 1}},
		{name: "利用者の集合", cond: application.TaskCountCondition{
			UserIDs: []uint{e.userID, e.otherID},
		}, want: application.TaskCountStats{Total: 4, Completed: 2}},
		{name: "該当なし", cond: application.TaskCountCondition{UserIDs: []uint{}},
			want: application.TaskCountStats{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := e.store.CountStats(t.Context(), tt.cond)
			if err != nil || got != tt.want {
				t.Errorf("CountStats() = %+v, %v, want %+v", got, err, tt.want)
			}
		})
	}
}

// findIDs は、FindByUserID の結果の識別子と総件数を返します。
func (e storeEnv) findIDs(status *application.TaskStatus, page, perPage int) ([]uint, int64) {
	e.t.Helper()

	tasks, total, err := e.store.FindByUserID(e.t.Context(), e.userID, status, page, perPage)
	if err != nil {
		e.t.Fatalf("FindByUserID() error = %v", err)
	}
	ids := []uint{}
	for _, task := range tasks {
		ids = append(ids, task.Task.ID)
	}

	return ids, total
}

func (e storeEnv) requireFound(
	status *application.TaskStatus, page, perPage int, total int64, want ...uint,
) {
	e.t.Helper()

	ids, got := e.findIDs(status, page, perPage)
	if !slices.Equal(ids, want) || got != total {
		e.t.Errorf("FindByUserID() = %v（総件数 %d）, want %v（%d）", ids, got, want, total)
	}
}

func TestTaskStore_FindByUserID(t *testing.T) {
	t.Run("本人のみ", func(t *testing.T) {
		e := newStoreEnv(t)
		own := e.task(e.userID, nil)
		e.task(e.otherID, nil)
		e.requireFound(nil, 1, 10, 1, own)
	})

	t.Run("状態の指定なし", func(t *testing.T) {
		e := newStoreEnv(t)
		notStarted := e.task(e.userID, map[string]any{"status": 0})
		inProgress := e.task(e.userID, map[string]any{"status": 1})
		e.task(e.userID, map[string]any{"status": 2})
		e.requireFound(nil, 1, 10, 2, notStarted, inProgress)
	})

	t.Run("状態の指定あり", func(t *testing.T) {
		e := newStoreEnv(t)
		e.task(e.userID, map[string]any{"status": 0})
		e.task(e.userID, map[string]any{"status": 1})
		completed := e.task(e.userID, map[string]any{"status": 2})
		status := application.TaskStatusCompleted
		e.requireFound(&status, 1, 10, 1, completed)
	})

	t.Run("並び順", func(t *testing.T) {
		e := newStoreEnv(t)
		late := e.task(e.userID, map[string]any{"due_date": "2026-12-20"})
		first := e.task(e.userID, map[string]any{"due_date": "2026-12-01"})
		second := e.task(e.userID, map[string]any{"due_date": "2026-12-01"})
		e.requireFound(nil, 1, 10, 3, first, second, late)
	})

	t.Run("論理削除", func(t *testing.T) {
		e := newStoreEnv(t)
		alive := e.task(e.userID, nil)
		e.task(e.userID, deletedNow())
		e.requireFound(nil, 1, 10, 1, alive)
	})

	t.Run("ページネーション", assertFindByUserIDPaginates)

	t.Run("単元の一括取得", assertFindByUserIDPreloadsUnits)

	t.Run("接続に失敗するとエラー", assertTaskStoreReadsFail)
}

func assertFindByUserIDPaginates(t *testing.T) {
	e := newStoreEnv(t)
	ids := []uint{e.task(e.userID, nil), e.task(e.userID, nil), e.task(e.userID, nil)}
	e.task(e.userID, map[string]any{"status": 2})
	e.requireFound(nil, 1, 2, 3, ids[0], ids[1])
	e.requireFound(nil, 2, 2, 3, ids[2])
	e.requireFound(nil, 3, 2, 3)
	e.requireFound(nil, math.MaxInt, 100, 3)
}

func assertTaskStoreReadsFail(t *testing.T) {
	store := application.NewTaskStore(closedDB(t))
	if _, _, err := store.FindByUserID(t.Context(), 1, nil, 1, 5); err == nil {
		t.Error("FindByUserID() error = nil, want error")
	}
	if _, err := store.FindByID(t.Context(), 1); err == nil ||
		errors.Is(err, application.ErrTaskNotFound) {
		t.Errorf("FindByID() error = %v, want 接続のエラー", err)
	}
	if _, err := store.FindByIDAndUserID(t.Context(), 1, 1); err == nil {
		t.Error("FindByIDAndUserID() error = nil, want error")
	}
	_, err := store.FindByUserIDAndDueDateRange(t.Context(), 1, date(1, 1), date(1, 2))
	if err == nil {
		t.Error("FindByUserIDAndDueDateRange() error = nil, want error")
	}
	if _, err := store.CountStats(t.Context(), application.TaskCountCondition{}); err == nil {
		t.Error("CountStats() error = nil, want error")
	}
}

// closedDB は、閉じた接続を返します。
func closedDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err == nil {
		err = sqlDB.Close()
	}
	if err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}

	return db
}

func assertFindByUserIDPreloadsUnits(t *testing.T) {
	e := newStoreEnv(t)
	first, second, third := e.task(e.userID, nil), e.task(e.userID, nil), e.task(e.userID, nil)
	unit1, unit2 := insertUnit(t, e.tx), insertUnit(t, e.tx)
	link(t, e.tx, first, unit1, unit2)
	link(t, e.tx, second, unit2)

	queries := 0
	err := e.tx.Callback().Query().After("gorm:query").Register("count_links",
		func(db *gorm.DB) {
			if db.Statement.Table == "task_units" {
				queries++
			}
		})
	if err != nil {
		t.Fatalf("コールバックの登録に失敗しました: %v", err)
	}

	tasks, _, err := e.store.FindByUserID(t.Context(), e.userID, nil, 1, 10)
	if err != nil {
		t.Fatalf("FindByUserID() error = %v", err)
	}

	want := map[uint][]uint{first: {unit1, unit2}, second: {unit2}, third: {}}
	got := map[uint][]uint{}
	for _, task := range tasks {
		got[task.Task.ID] = task.UnitIDs.Slice()
	}
	if !maps.EqualFunc(got, want, slices.Equal[[]uint]) {
		t.Errorf("単元 = %v, want %v", got, want)
	}
	if queries != 1 {
		t.Errorf("紐づけのクエリの回数 = %d, want 1", queries)
	}
}

func TestTaskStore_FindByIDAndUserID(t *testing.T) {
	e := newStoreEnv(t)
	taskID := e.task(e.userID, map[string]any{"priority": 4, "memo": "メモ", "goal_id": nil})
	unitID := insertUnit(t, e.tx)
	link(t, e.tx, taskID, unitID)

	t.Run("本人", func(t *testing.T) {
		got, err := e.store.FindByIDAndUserID(t.Context(), taskID, e.userID)
		if err != nil {
			t.Fatalf("FindByIDAndUserID() error = %v", err)
		}
		task := got.Task
		if task.ID != taskID || task.GoalID != 0 || task.Priority != application.PriorityHigh ||
			task.DueDate.String() != "2026/12/10" || task.Memo == nil || *task.Memo != "メモ" {
			t.Errorf("FindByIDAndUserID() = %+v", task)
		}
		if ids := got.UnitIDs.Slice(); !slices.Equal(ids, []uint{unitID}) {
			t.Errorf("UnitIDs = %v, want [%d]", ids, unitID)
		}
	})

	t.Run("他の生徒", func(t *testing.T) {
		_, err := e.store.FindByIDAndUserID(t.Context(), taskID, e.otherID)
		if !errors.Is(err, application.ErrTaskNotFound) {
			t.Errorf("FindByIDAndUserID() error = %v, want %v", err, application.ErrTaskNotFound)
		}
	})
}

func TestTaskStore_FindByID(t *testing.T) {
	e := newStoreEnv(t)
	taskID := e.task(e.otherID, nil)
	deletedID := e.task(e.userID, deletedNow())

	got, err := e.store.FindByID(t.Context(), taskID)
	if err != nil || got.ID != taskID || got.UserID != e.otherID {
		t.Errorf("FindByID() = %+v, %v", got, err)
	}
	if _, err = e.store.FindByID(t.Context(), deletedID); !errors.Is(
		err, application.ErrTaskNotFound) {
		t.Errorf("削除済みの FindByID() error = %v, want %v", err, application.ErrTaskNotFound)
	}
}
