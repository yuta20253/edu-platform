package application_test

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// mysqlLockWaitTimeout は、MySQL の行ロック待ちのタイムアウトのエラー番号です。
const mysqlLockWaitTimeout = 1205

// openGoalDB は、目標とタスクのテーブルを用意した接続を返します。
func openGoalDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.TaskUnits)

	return db
}

func setupTx(t *testing.T) *gorm.DB {
	t.Helper()

	return testdb.Begin(t, openGoalDB(t))
}

// closedDB は、閉じた接続を返します。
func closedDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("接続の取得に失敗しました: %v", err)
	}
	if err = sqlDB.Close(); err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}

	return db
}

// sqlRecorder は、発行した SQL を記録する logger です。
type sqlRecorder struct {
	logger.Interface
	mu   *sync.Mutex
	sqls *[]string
}

func (r sqlRecorder) Trace(
	_ context.Context, _ time.Time, fc func() (string, int64), _ error,
) {
	sql, _ := fc()

	r.mu.Lock()
	defer r.mu.Unlock()
	*r.sqls = append(*r.sqls, sql)
}

// recordSQL は、db の接続で発行する SQL を記録する *gorm.DB と、記録先を返します。
func recordSQL(db *gorm.DB) (*gorm.DB, *[]string) {
	sqls := &[]string{}
	recorder := sqlRecorder{Interface: logger.Discard, mu: &sync.Mutex{}, sqls: sqls}

	return db.Session(&gorm.Session{Logger: recorder}), sqls
}

func countContaining(sqls []string, part string) int {
	n := 0
	for _, s := range sqls {
		if strings.Contains(s, part) {
			n++
		}
	}

	return n
}

func insertStudent(t *testing.T, tx *gorm.DB) uint {
	t.Helper()

	suffix := testdb.Unique(t)

	return testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": "goal" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
}

// insertGoalRow は、目標を1件作ります。extra で列を上書きします。
func insertGoalRow(t *testing.T, tx *gorm.DB, userID uint, extra map[string]any) uint {
	t.Helper()

	values := map[string]any{"user_id": userID, "title": "目標", "due_date": "2026-12-27"}
	for k, v := range extra {
		values[k] = v
	}

	return testdb.Insert(t, tx, testdb.Goals, values)
}

func insertTaskRow(
	t *testing.T, tx *gorm.DB, userID, goalID uint, extra map[string]any,
) uint {
	t.Helper()

	values := map[string]any{
		"user_id": userID, "goal_id": goalID, "title": "タスク", "content": "内容",
	}
	for k, v := range extra {
		values[k] = v
	}

	return testdb.Insert(t, tx, testdb.Tasks, values)
}

// linkUnits は、単元を n 件作ってタスクに紐づけ、単元の識別子を返します。
func linkUnits(t *testing.T, tx *gorm.DB, taskID uint, n int) []uint {
	t.Helper()

	subject := testdb.Insert(t, tx, testdb.Subjects, map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})

	ids := make([]uint, 0, n)
	for range n {
		unit := testdb.Insert(t, tx, testdb.Units,
			map[string]any{"course_id": course, "unit_name": "単元"})
		testdb.Insert(t, tx, testdb.TaskUnits, map[string]any{"task_id": taskID, "unit_id": unit})
		ids = append(ids, unit)
	}

	return ids
}

func deletedAt() map[string]any {
	return map[string]any{"deleted_at": time.Now().UTC()}
}

func goalIDs(goals []application.GoalWithTasks) []uint {
	ids := make([]uint, 0, len(goals))
	for _, g := range goals {
		ids = append(ids, g.Goal.ID)
	}

	return ids
}

func taskIDs(tasks []application.TaskRef) []uint {
	ids := make([]uint, 0, len(tasks))
	for _, task := range tasks {
		ids = append(ids, task.ID)
	}
	slices.Sort(ids)

	return ids
}

// goalRow は、goals の行を DB の値のまま読んだものです。
type goalRow struct {
	UserID      uint
	Title       string
	Description *string
	DueDate     *time.Time
	Status      int
	DeletedAt   *time.Time
	UpdatedAt   time.Time
}

func readGoalRow(t *testing.T, tx *gorm.DB, id uint) goalRow {
	t.Helper()

	var row goalRow
	err := tx.Raw("SELECT user_id, title, description, due_date, status, deleted_at, updated_at"+
		" FROM goals WHERE id = ?", id).Scan(&row).Error
	if err != nil {
		t.Fatalf("目標の行の取得に失敗しました: %v", err)
	}

	return row
}

func requireListed(
	t *testing.T, store *application.GoalStore, userID uint, page, perPage int,
) ([]application.GoalWithTasks, int64) {
	t.Helper()

	goals, total, err := store.FindByUserID(t.Context(), userID, page, perPage)
	if err != nil {
		t.Fatalf("FindByUserID() error = %v", err)
	}

	return goals, total
}

func TestGoalStore_FindByUserID(t *testing.T) {
	t.Run("本人の目標だけ", assertListOwnGoals)
	t.Run("期限とidの昇順", assertListOrder)
	t.Run("削除済みを含まない", assertListExcludesDeleted)
	t.Run("ページと総件数", assertListPagination)
	t.Run("タスクのクエリは1回", assertListTaskQueryOnce)
	t.Run("単元のidを詰める", assertListUnitIDs)
}

func assertListOwnGoals(t *testing.T) {
	tx := setupTx(t)
	userID, otherID := insertStudent(t, tx), insertStudent(t, tx)
	own := insertGoalRow(t, tx, userID, nil)
	insertGoalRow(t, tx, otherID, nil)

	goals, total := requireListed(t, application.NewGoalStore(tx), userID, 1, 5)

	if total != 1 || !slices.Equal(goalIDs(goals), []uint{own}) {
		t.Errorf("FindByUserID() = %v, %d, want [%d], 1", goalIDs(goals), total, own)
	}
}

func assertListOrder(t *testing.T) {
	tx := setupTx(t)
	userID := insertStudent(t, tx)
	late := insertGoalRow(t, tx, userID, map[string]any{"due_date": "2027-01-01"})
	sameFirst := insertGoalRow(t, tx, userID, map[string]any{"due_date": "2026-12-01"})
	sameSecond := insertGoalRow(t, tx, userID, map[string]any{"due_date": "2026-12-01"})
	early := insertGoalRow(t, tx, userID, map[string]any{"due_date": "2026-11-01"})
	undated := insertGoalRow(t, tx, userID, map[string]any{"due_date": nil})

	goals, _ := requireListed(t, application.NewGoalStore(tx), userID, 1, 10)

	want := []uint{undated, early, sameFirst, sameSecond, late}
	if !slices.Equal(goalIDs(goals), want) {
		t.Errorf("並び = %v, want %v", goalIDs(goals), want)
	}
	if !goals[0].Goal.DueDate.IsZero() || goals[1].Goal.DueDate.String() != "2026/11/01" {
		t.Errorf("期限 = %q, %q, want 未設定, 2026/11/01",
			goals[0].Goal.DueDate.String(), goals[1].Goal.DueDate.String())
	}
}

func assertListExcludesDeleted(t *testing.T) {
	tx := setupTx(t)
	userID := insertStudent(t, tx)
	alive := insertGoalRow(t, tx, userID, nil)
	insertGoalRow(t, tx, userID, deletedAt())

	goals, total := requireListed(t, application.NewGoalStore(tx), userID, 1, 5)

	if total != 1 || !slices.Equal(goalIDs(goals), []uint{alive}) {
		t.Errorf("FindByUserID() = %v, %d, want [%d], 1", goalIDs(goals), total, alive)
	}
}

func assertListPagination(t *testing.T) {
	tx := setupTx(t)
	userID := insertStudent(t, tx)
	var ids []uint
	for range 5 {
		ids = append(ids, insertGoalRow(t, tx, userID, nil))
	}
	insertGoalRow(t, tx, userID, deletedAt())
	store := application.NewGoalStore(tx)

	tests := []struct {
		page int
		want []uint
	}{
		{page: 1, want: ids[:2]},
		{page: 2, want: ids[2:4]},
		{page: 3, want: ids[4:]},
		{page: 4, want: []uint{}},
		// 読み飛ばす件数が int に収まらないページは、1ページ目にせず空にする
		{page: math.MaxInt, want: []uint{}},
	}
	for _, tt := range tests {
		goals, total := requireListed(t, store, userID, tt.page, 2)
		if total != 5 || !slices.Equal(goalIDs(goals), tt.want) {
			t.Errorf("page=%d: %v, %d, want %v, 5", tt.page, goalIDs(goals), total, tt.want)
		}
	}
}

func assertListTaskQueryOnce(t *testing.T) {
	tx := setupTx(t)
	userID := insertStudent(t, tx)
	var want []uint
	for range 3 {
		goalID := insertGoalRow(t, tx, userID, nil)
		want = append(want, insertTaskRow(t, tx, userID, goalID, nil))
		want = append(want, insertTaskRow(t, tx, userID, goalID, nil))
	}
	insertGoalRow(t, tx, userID, nil)
	recorded, sqls := recordSQL(tx)

	goals, _ := requireListed(t, application.NewGoalStore(recorded), userID, 1, 5)

	var got []uint
	for _, g := range goals {
		for _, task := range g.Tasks {
			if task.GoalID == nil || *task.GoalID != g.Goal.ID {
				t.Errorf("目標%dに別の目標のタスク%dがあります", g.Goal.ID, task.ID)
			}
			got = append(got, task.ID)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("タスク = %v, want %v", got, want)
	}
	if n := countContaining(*sqls, "FROM `tasks`"); n != 1 {
		t.Errorf("tasks のクエリ = %d回, want 1（%q）", n, *sqls)
	}
}

func assertListUnitIDs(t *testing.T) {
	tx := setupTx(t)
	userID := insertStudent(t, tx)
	goalID := insertGoalRow(t, tx, userID, nil)
	withUnits := insertTaskRow(t, tx, userID, goalID, nil)
	withoutUnits := insertTaskRow(t, tx, userID, goalID, nil)
	anotherWithUnits := insertTaskRow(t, tx, userID, goalID, nil)
	first := linkUnits(t, tx, withUnits, 2)
	second := linkUnits(t, tx, anotherWithUnits, 1)
	recorded, sqls := recordSQL(tx)
	store := application.NewGoalStore(recorded)

	listed, _ := requireListed(t, store, userID, 1, 5)
	found, err := store.FindByIDAndUserID(t.Context(), goalID, userID)
	if err != nil {
		t.Fatalf("FindByIDAndUserID() error = %v", err)
	}

	want := map[uint][]uint{withUnits: first, withoutUnits: {}, anotherWithUnits: second}
	for _, tasks := range [][]application.TaskRef{listed[0].Tasks, found.Tasks} {
		for _, task := range tasks {
			got := slices.Clone(task.UnitIDs)
			slices.Sort(got)
			if !slices.Equal(got, want[task.ID]) {
				t.Errorf("タスク%dの単元 = %v, want %v", task.ID, got, want[task.ID])
			}
		}
	}
	if n := countContaining(*sqls, "FROM `task_units`"); n != 2 {
		t.Errorf("task_units のクエリ = %d回, want 2（一覧と詳細で1回ずつ）", n)
	}
}

func TestGoalStore_FindByIDAndUserID(t *testing.T) {
	t.Run("本人の目標とタスク", assertFindOwnGoalWithTasks)

	t.Run("他ユーザー", func(t *testing.T) {
		tx := setupTx(t)
		userID, otherID := insertStudent(t, tx), insertStudent(t, tx)
		goalID := insertGoalRow(t, tx, userID, nil)

		_, err := application.NewGoalStore(tx).FindByIDAndUserID(t.Context(), goalID, otherID)
		if !errors.Is(err, application.ErrGoalNotFound) {
			t.Errorf("error = %v, want ErrGoalNotFound", err)
		}
	})

	t.Run("削除済み", func(t *testing.T) {
		tx := setupTx(t)
		userID := insertStudent(t, tx)
		goalID := insertGoalRow(t, tx, userID, deletedAt())

		_, err := application.NewGoalStore(tx).FindByIDAndUserID(t.Context(), goalID, userID)
		if !errors.Is(err, application.ErrGoalNotFound) {
			t.Errorf("error = %v, want ErrGoalNotFound", err)
		}
	})

	t.Run("削除済みのタスクを含まない", func(t *testing.T) {
		tx := setupTx(t)
		userID := insertStudent(t, tx)
		goalID := insertGoalRow(t, tx, userID, nil)
		alive := insertTaskRow(t, tx, userID, goalID, nil)
		insertTaskRow(t, tx, userID, goalID, deletedAt())
		store := application.NewGoalStore(tx)

		found, err := store.FindByIDAndUserID(t.Context(), goalID, userID)
		if err != nil {
			t.Fatalf("FindByIDAndUserID() error = %v", err)
		}
		listed, _ := requireListed(t, store, userID, 1, 5)

		for _, tasks := range [][]application.TaskRef{found.Tasks, listed[0].Tasks} {
			if !slices.Equal(taskIDs(tasks), []uint{alive}) {
				t.Errorf("Tasks = %v, want [%d]", taskIDs(tasks), alive)
			}
		}
	})
}

func assertFindOwnGoalWithTasks(t *testing.T) {
	tx := setupTx(t)
	userID := insertStudent(t, tx)
	goalID := insertGoalRow(t, tx, userID, map[string]any{"description": "説明", "status": 1})
	otherGoalID := insertGoalRow(t, tx, userID, nil)
	taskID := insertTaskRow(t, tx, userID, goalID, map[string]any{
		"priority": 5, "status": 2, "due_date": "2026-12-20",
		"completed_at": time.Date(2026, 12, 19, 15, 0, 0, 0, time.UTC),
	})
	insertTaskRow(t, tx, userID, otherGoalID, nil)

	got, err := application.NewGoalStore(tx).FindByIDAndUserID(t.Context(), goalID, userID)
	if err != nil {
		t.Fatalf("FindByIDAndUserID() error = %v", err)
	}

	g := got.Goal
	if g.ID != goalID || g.Title != "目標" || g.Description == nil || *g.Description != "説明" ||
		g.Status != application.GoalStatusInProgress || g.DueDate.String() != "2026/12/27" {
		t.Errorf("Goal = %+v", g)
	}
	if !slices.Equal(taskIDs(got.Tasks), []uint{taskID}) {
		t.Fatalf("Tasks = %v, want [%d]", taskIDs(got.Tasks), taskID)
	}
	task := got.Tasks[0]
	if task.Priority != application.TaskRefPriorityVeryHigh || task.CompletedAt == nil ||
		task.Status != application.TaskRefStatusCompleted || task.DueDate == nil ||
		task.Title != "タスク" || task.Content != "内容" || task.UserID != userID {
		t.Errorf("Task = %+v", task)
	}
}

// committedGoal は、別の接続から見えるようにコミットした目標を作り、テストの終了時に削除します。
func committedGoal(t *testing.T, db *gorm.DB) (goalID, userID uint) {
	t.Helper()

	err := db.Transaction(func(tx *gorm.DB) error {
		userID = insertStudent(t, tx)
		goalID = insertGoalRow(t, tx, userID, nil)

		return nil
	})
	if err != nil {
		t.Fatalf("テストデータの作成に失敗しました: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Exec("DELETE FROM goals WHERE id = ?", goalID).Error; err != nil {
			t.Errorf("目標の削除に失敗しました: %v", err)
		}
		if err := db.Exec("DELETE FROM users WHERE id = ?", userID).Error; err != nil {
			t.Errorf("利用者の削除に失敗しました: %v", err)
		}
	})

	return goalID, userID
}

// updateTitleFromOtherConnection は、別の接続で目標を更新し、そのエラーを返します。
// ロック待ちは1秒で打ち切ります。
func updateTitleFromOtherConnection(t *testing.T, goalID uint) error {
	t.Helper()

	var updateErr error
	err := testdb.Open(t).Connection(func(conn *gorm.DB) error {
		if err := conn.Exec("SET SESSION innodb_lock_wait_timeout = 1").Error; err != nil {
			return err
		}
		updateErr = conn.Exec("UPDATE goals SET title = '変更' WHERE id = ?", goalID).Error

		return nil
	})
	if err != nil {
		t.Fatalf("別の接続の準備に失敗しました: %v", err)
	}

	return updateErr
}

func TestGoalStore_FindByIDAndUserIDForUpdate(t *testing.T) {
	t.Run("本人の目標をタスクなしで取得する", func(t *testing.T) {
		tx := setupTx(t)
		userID := insertStudent(t, tx)
		goalID := insertGoalRow(t, tx, userID, nil)
		insertTaskRow(t, tx, userID, goalID, nil)
		recorded, sqls := recordSQL(tx)

		got, err := application.NewGoalStore(recorded).
			FindByIDAndUserIDForUpdate(t.Context(), goalID, userID)
		if err != nil || got.ID != goalID {
			t.Fatalf("FindByIDAndUserIDForUpdate() = %+v, %v", got, err)
		}
		if n := countContaining(*sqls, "`tasks`"); n != 0 {
			t.Errorf("tasks のクエリ = %d回, want 0", n)
		}
		if n := countContaining(*sqls, "FOR UPDATE"); n != 1 {
			t.Errorf("FOR UPDATE のクエリ = %d回, want 1（%q）", n, *sqls)
		}
	})

	t.Run("他ユーザーと削除済みは見つからない", func(t *testing.T) {
		tx := setupTx(t)
		userID, otherID := insertStudent(t, tx), insertStudent(t, tx)
		others := insertGoalRow(t, tx, otherID, nil)
		deleted := insertGoalRow(t, tx, userID, deletedAt())
		store := application.NewGoalStore(tx)

		for _, id := range []uint{others, deleted} {
			_, err := store.FindByIDAndUserIDForUpdate(t.Context(), id, userID)
			if !errors.Is(err, application.ErrGoalNotFound) {
				t.Errorf("id=%d: error = %v, want ErrGoalNotFound", id, err)
			}
		}
	})

	t.Run("トランザクションの内側で行がロックされる", func(t *testing.T) {
		db := openGoalDB(t)
		goalID, userID := committedGoal(t, db)
		store := application.NewGoalStore(db)

		var updateErr error
		err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, _ *gorm.DB) error {
			if _, err := store.FindByIDAndUserIDForUpdate(ctx, goalID, userID); err != nil {
				return err
			}
			updateErr = updateTitleFromOtherConnection(t, goalID)

			return nil
		})
		if err != nil {
			t.Fatalf("RunInTx() error = %v", err)
		}

		var mysqlErr *mysql.MySQLError
		if !errors.As(updateErr, &mysqlErr) || mysqlErr.Number != mysqlLockWaitTimeout {
			t.Errorf("別接続の更新 error = %v, want ロック待ちのタイムアウト", updateErr)
		}
	})
}

func TestGoalStore_FindByID(t *testing.T) {
	tx := setupTx(t)
	otherID := insertStudent(t, tx)
	goalID := insertGoalRow(t, tx, otherID, nil)
	deleted := insertGoalRow(t, tx, otherID, deletedAt())
	store := application.NewGoalStore(tx)

	got, err := store.FindByID(t.Context(), goalID)
	if err != nil || got.ID != goalID || got.UserID != otherID {
		t.Errorf("FindByID() = %+v, %v", got, err)
	}

	if _, err = store.FindByID(t.Context(), deleted); !errors.Is(err, application.ErrGoalNotFound) {
		t.Errorf("削除済みの error = %v, want ErrGoalNotFound", err)
	}
}

func TestGoalStore_FindSummaryByIDAndUserID(t *testing.T) {
	tx := setupTx(t)
	userID, otherID := insertStudent(t, tx), insertStudent(t, tx)
	goalID := insertGoalRow(t, tx, userID, nil)
	insertTaskRow(t, tx, userID, goalID, nil)
	others := insertGoalRow(t, tx, otherID, nil)
	deleted := insertGoalRow(t, tx, userID, deletedAt())
	recorded, sqls := recordSQL(tx)
	store := application.NewGoalStore(recorded)

	got, err := store.FindSummaryByIDAndUserID(t.Context(), goalID, userID)
	if err != nil || got.ID != goalID || got.DueDate.String() != "2026/12/27" {
		t.Errorf("FindSummaryByIDAndUserID() = %+v, %v", got, err)
	}
	if n := countContaining(*sqls, "`tasks`"); n != 0 {
		t.Errorf("tasks のクエリ = %d回, want 0", n)
	}

	for _, id := range []uint{others, deleted} {
		_, err = store.FindSummaryByIDAndUserID(t.Context(), id, userID)
		if !errors.Is(err, application.ErrGoalNotFound) {
			t.Errorf("id=%d: error = %v, want ErrGoalNotFound", id, err)
		}
	}
}

func TestGoalStore_FindByUserIDAndDueDateRange(t *testing.T) {
	tx := setupTx(t)
	userID, otherID := insertStudent(t, tx), insertStudent(t, tx)
	goal := func(userID uint, due any) uint {
		return insertGoalRow(t, tx, userID, map[string]any{"due_date": due})
	}
	goal(userID, "2026-11-30")
	start := goal(userID, "2026-12-01")
	end := goal(userID, "2026-12-31")
	goal(userID, "2027-01-01")
	goal(userID, nil)
	goal(otherID, "2026-12-15")
	insertGoalRow(t, tx, userID, map[string]any{
		"due_date": "2026-12-15", "deleted_at": time.Now().UTC(),
	})
	jst := time.FixedZone("Asia/Tokyo", 9*60*60)

	for _, location := range []*time.Location{time.UTC, jst} {
		got, err := application.NewGoalStore(tx).FindByUserIDAndDueDateRange(t.Context(), userID,
			time.Date(2026, 12, 1, 0, 0, 0, 0, location),
			time.Date(2026, 12, 31, 0, 0, 0, 0, location))
		if err != nil {
			t.Fatalf("FindByUserIDAndDueDateRange() error = %v", err)
		}

		ids := make([]uint, 0, len(got))
		for _, g := range got {
			ids = append(ids, g.ID)
		}
		slices.Sort(ids)
		if !slices.Equal(ids, []uint{start, end}) {
			t.Errorf("%v: ids = %v, want %v", location, ids, []uint{start, end})
		}
	}
}

func TestGoalStore_Create(t *testing.T) {
	t.Run("statusは0", func(t *testing.T) {
		tx := setupTx(t)
		userID := insertStudent(t, tx)
		description := "説明"
		goal := &application.Goal{
			UserID: userID, Title: "目標", Description: &description,
			DueDate: mustDueDate(t, "2026-12-27"), Status: application.GoalStatusCompleted,
		}

		if err := application.NewGoalStore(tx).Create(t.Context(), goal); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
		if goal.ID == 0 || goal.Status != application.GoalStatusNotStarted {
			t.Fatalf("goal = %+v, want IDが採番され未着手", goal)
		}

		row := readGoalRow(t, tx, goal.ID)
		if row.Status != 0 || row.UserID != userID || row.Title != "目標" ||
			row.Description == nil || *row.Description != description ||
			row.DueDate == nil || row.DueDate.Format(time.DateOnly) != "2026-12-27" {
			t.Errorf("row = %+v", row)
		}
	})

	t.Run("期限なしはNULL", func(t *testing.T) {
		tx := setupTx(t)
		goal := &application.Goal{UserID: insertStudent(t, tx), Title: "目標"}

		if err := application.NewGoalStore(tx).Create(t.Context(), goal); err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		if row := readGoalRow(t, tx, goal.ID); row.DueDate != nil || row.Description != nil {
			t.Errorf("row = %+v, want due_date・description が NULL", row)
		}
	})
}

// updateGoal は、説明のある目標を作り、changes を反映して Update した後の行を返します。
func updateGoal(t *testing.T, changes func(g *application.Goal)) (before, after goalRow) {
	t.Helper()

	tx := setupTx(t)
	userID := insertStudent(t, tx)
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	goalID := insertGoalRow(t, tx, userID, map[string]any{
		"description": "説明", "status": 1, "updated_at": past,
	})
	before = readGoalRow(t, tx, goalID)

	goal := &application.Goal{
		ID: goalID, UserID: userID, Title: "変更後", DueDate: mustDueDate(t, "2027-01-02"),
		Status: application.GoalStatusCompleted,
	}
	changes(goal)
	if err := application.NewGoalStore(tx).Update(t.Context(), goal); err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	return before, readGoalRow(t, tx, goalID)
}

func TestGoalStore_Update(t *testing.T) {
	t.Run("3列だけ更新", func(t *testing.T) {
		before, after := updateGoal(t, func(g *application.Goal) {
			description := "新しい説明"
			g.Description = &description
		})

		if after.Title != "変更後" || after.Description == nil || *after.Description != "新しい説明" ||
			after.DueDate == nil || after.DueDate.Format(time.DateOnly) != "2027-01-02" {
			t.Errorf("after = %+v", after)
		}
		if after.Status != before.Status || after.UserID != before.UserID {
			t.Errorf("status・user_id = %d・%d, want %d・%d",
				after.Status, after.UserID, before.Status, before.UserID)
		}
		if !after.UpdatedAt.After(before.UpdatedAt) {
			t.Errorf("updated_at = %v, want %v より後", after.UpdatedAt, before.UpdatedAt)
		}
	})

	t.Run("説明をNULLにする", func(t *testing.T) {
		_, after := updateGoal(t, func(*application.Goal) {})

		if after.Description != nil {
			t.Errorf("description = %q, want NULL", *after.Description)
		}
	})

	t.Run("他ユーザーの識別子では更新しない", func(t *testing.T) {
		before, after := updateGoal(t, func(g *application.Goal) { g.UserID++ })

		if after.Title != before.Title {
			t.Errorf("title = %q, want %q", after.Title, before.Title)
		}
	})
}

func TestGoalStore_UpdateStatus(t *testing.T) {
	tx := setupTx(t)
	userID := insertStudent(t, tx)
	past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	goalID := insertGoalRow(t, tx, userID, map[string]any{"description": "説明", "updated_at": past})
	before := readGoalRow(t, tx, goalID)

	err := application.NewGoalStore(tx).
		UpdateStatus(t.Context(), goalID, application.GoalStatusCompleted)
	if err != nil {
		t.Fatalf("UpdateStatus() error = %v", err)
	}

	after := readGoalRow(t, tx, goalID)
	if after.Status != 2 {
		t.Errorf("status = %d, want 2", after.Status)
	}
	if after.Title != before.Title || *after.Description != *before.Description ||
		!after.DueDate.Equal(*before.DueDate) || after.UserID != before.UserID ||
		after.DeletedAt != nil {
		t.Errorf("status と updated_at 以外が変わっています: %+v → %+v", before, after)
	}
	if !after.UpdatedAt.After(before.UpdatedAt) {
		t.Errorf("updated_at = %v, want %v より後", after.UpdatedAt, before.UpdatedAt)
	}
}

func TestGoalStore_SoftDelete(t *testing.T) {
	t.Run("論理削除", func(t *testing.T) {
		tx := setupTx(t)
		userID := insertStudent(t, tx)
		past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		goalID := insertGoalRow(t, tx, userID, map[string]any{"updated_at": past})

		if err := application.NewGoalStore(tx).SoftDelete(t.Context(), goalID); err != nil {
			t.Fatalf("SoftDelete() error = %v", err)
		}

		row := readGoalRow(t, tx, goalID)
		if row.UserID != userID {
			t.Fatalf("行が残っていません: %+v", row)
		}
		if row.DeletedAt == nil || !row.UpdatedAt.Equal(*row.DeletedAt) {
			t.Errorf("deleted_at = %v, updated_at = %v, want 同じ現在時刻", row.DeletedAt, row.UpdatedAt)
		}
	})

	t.Run("タスクは残る", func(t *testing.T) {
		tx := setupTx(t)
		userID := insertStudent(t, tx)
		goalID := insertGoalRow(t, tx, userID, nil)
		insertTaskRow(t, tx, userID, goalID, nil)

		if err := application.NewGoalStore(tx).SoftDelete(t.Context(), goalID); err != nil {
			t.Fatalf("SoftDelete() error = %v", err)
		}

		var n int64
		err := tx.Raw("SELECT COUNT(*) FROM tasks WHERE goal_id = ? AND deleted_at IS NULL", goalID).
			Scan(&n).Error
		if err != nil || n != 1 {
			t.Errorf("tasks の件数 = %d, %v, want 1", n, err)
		}
	})
}

func TestGoalStore_Errors(t *testing.T) {
	openGoalDB(t)
	store := application.NewGoalStore(closedDB(t))
	ctx := t.Context()
	now := time.Now()
	goal := &application.Goal{ID: 1, UserID: 1, Title: "目標"}

	calls := map[string]func() error{
		"FindByUserID": func() error { _, _, err := store.FindByUserID(ctx, 1, 1, 5); return err },
		"FindByIDAndUserID": func() error {
			_, err := store.FindByIDAndUserID(ctx, 1, 1)
			return err
		},
		"FindByIDAndUserIDForUpdate": func() error {
			_, err := store.FindByIDAndUserIDForUpdate(ctx, 1, 1)
			return err
		},
		"FindByID": func() error { _, err := store.FindByID(ctx, 1); return err },
		"FindSummaryByIDAndUserID": func() error {
			_, err := store.FindSummaryByIDAndUserID(ctx, 1, 1)
			return err
		},
		"FindByUserIDAndDueDateRange": func() error {
			_, err := store.FindByUserIDAndDueDateRange(ctx, 1, now, now)
			return err
		},
		"Create":       func() error { return store.Create(ctx, goal) },
		"Update":       func() error { return store.Update(ctx, goal) },
		"UpdateStatus": func() error { return store.UpdateStatus(ctx, 1, 0) },
		"SoftDelete":   func() error { return store.SoftDelete(ctx, 1) },
	}

	for name, call := range calls {
		if err := call(); err == nil || errors.Is(err, application.ErrGoalNotFound) {
			t.Errorf("%s() error = %v, want 接続の失敗", name, err)
		}
	}
}

// TestGoalStore_WriteErrors は、書き込みの失敗が、開始の失敗もクエリの失敗も、
// 操作の分かる文言を1回だけ付けて返ることを確かめます。
func TestGoalStore_WriteErrors(t *testing.T) {
	goal := &application.Goal{ID: 1, UserID: 1, Title: "目標"}
	operations := []struct {
		name, message string
		call          func(context.Context, *application.GoalStore) error
	}{
		{"Create", "目標の作成に失敗しました", func(ctx context.Context, s *application.GoalStore) error {
			return s.Create(ctx, &application.Goal{UserID: 1, Title: "目標"})
		}},
		{"Update", "目標の更新に失敗しました", func(ctx context.Context, s *application.GoalStore) error {
			return s.Update(ctx, goal)
		}},
		{"UpdateStatus", "目標の状態の更新に失敗しました",
			func(ctx context.Context, s *application.GoalStore) error {
				return s.UpdateStatus(ctx, 1, application.GoalStatusCompleted)
			}},
		{"SoftDelete", "目標の削除に失敗しました",
			func(ctx context.Context, s *application.GoalStore) error {
				return s.SoftDelete(ctx, 1)
			}},
	}
	requireWrapped := func(t *testing.T, err, want error, message string) {
		t.Helper()

		if !errors.Is(err, want) || strings.Count(err.Error(), message) != 1 {
			t.Errorf("error = %v, want %q を1回だけ含む %v", err, message, want)
		}
	}

	for _, op := range operations {
		t.Run(op.name+"の開始の失敗", func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			err := op.call(ctx, application.NewGoalStore(openGoalDB(t)))

			requireWrapped(t, err, context.Canceled, op.message)
		})

		t.Run(op.name+"のクエリの失敗", func(t *testing.T) {
			db := openGoalDB(t)
			want := errors.New("クエリの失敗")
			fail := func(d *gorm.DB) { _ = d.AddError(want) }
			err := errors.Join(
				db.Callback().Create().Before("gorm:create").Register("test:fail", fail),
				db.Callback().Update().Before("gorm:update").Register("test:fail", fail))
			if err != nil {
				t.Fatalf("コールバックの登録に失敗しました: %v", err)
			}

			err = op.call(t.Context(), application.NewGoalStore(db))

			requireWrapped(t, err, want, op.message)
		})
	}
}
