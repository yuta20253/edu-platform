package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
)

// startedAt は、テストで作る学習ログの開始時刻です。
var startedAt = time.Date(2026, 11, 6, 12, 34, 56, 789012000, time.UTC)

// env は、利用者・タスク・単元を持つテスト用のトランザクションです。
type env struct {
	tx                            *gorm.DB
	userID, taskID, unitID        uint
	otherTaskID, otherUnitID      uint
	otherUserID, otherUsersTaskID uint
}

func newEnv(t *testing.T) env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.StudyLogs)
	e := env{tx: testdb.Begin(t, db)}
	e.userID = e.user(t)
	e.otherUserID = e.user(t)
	e.taskID = e.task(t, e.userID)
	e.otherTaskID = e.task(t, e.userID)
	e.otherUsersTaskID = e.task(t, e.otherUserID)
	subject := testdb.Insert(t, e.tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, e.tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	unit := map[string]any{"course_id": course, "unit_name": "単元"}
	e.unitID = testdb.Insert(t, e.tx, testdb.Units, unit)
	e.otherUnitID = testdb.Insert(t, e.tx, testdb.Units, unit)

	return e
}

func (e env) user(t *testing.T) uint {
	t.Helper()

	suffix := testdb.Unique(t)

	return testdb.Insert(t, e.tx, testdb.Users, map[string]any{
		"email": "studylog" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
}

func (e env) task(t *testing.T, userID uint) uint {
	t.Helper()

	return testdb.Insert(t, e.tx, testdb.Tasks,
		map[string]any{"user_id": userID, "title": "タスク", "content": "内容"})
}

// log は、userID の学習ログを1件作ります。extra は列の値を上書きします。
func (e env) log(t *testing.T, extra map[string]any) uint {
	t.Helper()

	values := map[string]any{
		"user_id": e.userID, "task_id": e.taskID, "unit_id": e.unitID, "started_at": startedAt,
	}
	for column, value := range extra {
		values[column] = value
	}

	return testdb.Insert(t, e.tx, testdb.StudyLogs, values)
}

// row は、study_logs の1行を読み直します。
func (e env) row(t *testing.T, id uint) application.StudyLog {
	t.Helper()

	var row application.StudyLog
	if err := e.tx.Raw("SELECT * FROM study_logs WHERE id = ?", id).Scan(&row).Error; err != nil {
		t.Fatalf("学習ログの読み直しに失敗しました: %v", err)
	}

	return row
}

func (e env) newLog() *application.StudyLog {
	return &application.StudyLog{
		UserID: e.userID, TaskID: e.taskID, UnitID: e.unitID,
		Status: application.StudyLogStatusStudying, StartedAt: startedAt,
	}
}

func canceled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

func TestStudyLogStore_FindByIDAndUserIDAndTaskUnit(t *testing.T) {
	e := newEnv(t)
	store := application.NewStudyLogStore(e.tx)
	id := e.log(t, nil)
	deleted := e.log(t, map[string]any{"deleted_at": startedAt})

	t.Run("4つの識別子が一致する", func(t *testing.T) {
		got, err := store.FindByIDAndUserIDAndTaskUnit(t.Context(), e.userID, e.taskID, e.unitID, id)
		if err != nil {
			t.Fatalf("FindByIDAndUserIDAndTaskUnit() error = %v", err)
		}
		if got.ID != id || got.UserID != e.userID || got.TaskID != e.taskID ||
			got.UnitID != e.unitID || !got.StartedAt.Equal(startedAt) {
			t.Errorf("FindByIDAndUserIDAndTaskUnit() = %+v", got)
		}
	})

	t.Run("論理削除済みも取得する", func(t *testing.T) {
		got, err := store.FindByIDAndUserIDAndTaskUnit(t.Context(), e.userID, e.taskID, e.unitID, deleted)
		if err != nil || got.ID != deleted || got.DeletedAt == nil {
			t.Errorf("FindByIDAndUserIDAndTaskUnit() = %+v, %v", got, err)
		}
	})

	mismatches := []struct {
		name                          string
		userID, taskID, unitID, logID uint
	}{
		{"user_idが異なる", e.otherUserID, e.taskID, e.unitID, id},
		{"task_idが異なる", e.userID, e.otherTaskID, e.unitID, id},
		{"unit_idが異なる", e.userID, e.taskID, e.otherUnitID, id},
		{"idが0", e.userID, e.taskID, e.unitID, 0},
	}
	for _, tt := range mismatches {
		t.Run(tt.name, func(t *testing.T) {
			_, err := store.FindByIDAndUserIDAndTaskUnit(
				t.Context(), tt.userID, tt.taskID, tt.unitID, tt.logID,
			)
			if !errors.Is(err, application.ErrStudyLogNotFound) {
				t.Errorf("FindByIDAndUserIDAndTaskUnit() error = %v, want ErrStudyLogNotFound", err)
			}
		})
	}

	t.Run("その他の失敗を返す", func(t *testing.T) {
		_, err := store.FindByIDAndUserIDAndTaskUnit(canceled(), e.userID, e.taskID, e.unitID, id)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("FindByIDAndUserIDAndTaskUnit() error = %v, want context.Canceled", err)
		}
	})
}

func TestStudyLogStore_Create(t *testing.T) {
	e := newEnv(t)
	store := application.NewStudyLogStore(e.tx)

	t.Run("学習中で保存する", func(t *testing.T) {
		log := e.newLog()

		if err := store.Create(t.Context(), log); err != nil {
			t.Fatalf("Create() error = %v", err)
		}

		got := e.row(t, log.ID)
		if got.Status != application.StudyLogStatusStudying || !got.StartedAt.Equal(startedAt) {
			t.Errorf("status = %v, started_at = %v", got.Status, got.StartedAt)
		}
		if got.EndedAt != nil || got.DurationMinutes != nil || got.DeletedAt != nil {
			t.Errorf("NULL の列に値があります: %+v", got)
		}
		if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
			t.Errorf("created_at = %v, updated_at = %v", got.CreatedAt, got.UpdatedAt)
		}
	})

	t.Run("同じタスクと単元に複数作れる", func(t *testing.T) {
		first, second := e.newLog(), e.newLog()

		for _, log := range []*application.StudyLog{first, second} {
			if err := store.Create(t.Context(), log); err != nil {
				t.Fatalf("Create() error = %v", err)
			}
		}
		if first.ID == second.ID {
			t.Errorf("ID = %d, %d, want 異なる値", first.ID, second.ID)
		}
	})

	t.Run("失敗を返す", func(t *testing.T) {
		if err := store.Create(canceled(), e.newLog()); !errors.Is(err, context.Canceled) {
			t.Errorf("Create() error = %v, want context.Canceled", err)
		}
	})
}

// completionLog は、id の学習ログを10分で完了にする値を返します。
func completionLog(id uint) *application.StudyLog {
	endedAt, minutes := startedAt.Add(10*time.Minute), 10

	return &application.StudyLog{
		ID: id, Status: application.StudyLogStatusCompleted,
		EndedAt: &endedAt, DurationMinutes: &minutes,
	}
}

func TestStudyLogStore_UpdateCompletion(t *testing.T) {
	t.Run("完了の列だけを更新する", assertUpdatesCompletionColumns)
	t.Run("呼び出し側のトランザクションが無ければ自ら開始する", assertUpdateStartsTransaction)
	t.Run("呼び出し側のトランザクションに参加する", assertUpdateJoinsTransaction)
	t.Run("失敗を返す", func(t *testing.T) {
		e := newEnv(t)
		log := completionLog(e.log(t, nil))

		err := application.NewStudyLogStore(e.tx).UpdateCompletion(canceled(), log)

		if !errors.Is(err, context.Canceled) {
			t.Errorf("UpdateCompletion() error = %v, want context.Canceled", err)
		}
	})
}

func assertUpdatesCompletionColumns(t *testing.T) {
	e := newEnv(t)
	past := startedAt.Add(-time.Hour)
	id := e.log(t, map[string]any{"updated_at": past})
	log := completionLog(id)
	// 更新の対象でない列の値は、指定しても反映しない
	log.UserID, log.TaskID, log.UnitID = e.otherUserID, e.otherTaskID, e.otherUnitID
	log.StartedAt, log.DeletedAt = past, &past

	if err := application.NewStudyLogStore(e.tx).UpdateCompletion(t.Context(), log); err != nil {
		t.Fatalf("UpdateCompletion() error = %v", err)
	}

	got := e.row(t, id)
	if got.Status != application.StudyLogStatusCompleted || got.EndedAt == nil ||
		!got.EndedAt.Equal(*log.EndedAt) || got.DurationMinutes == nil || *got.DurationMinutes != 10 {
		t.Errorf("完了の列 = %+v", got)
	}
	if got.UserID != e.userID || got.TaskID != e.taskID || got.UnitID != e.unitID ||
		!got.StartedAt.Equal(startedAt) || got.DeletedAt != nil {
		t.Errorf("対象外の列が変わりました: %+v", got)
	}
	if !got.UpdatedAt.After(past) {
		t.Errorf("updated_at = %v, want %v より後", got.UpdatedAt, past)
	}
}

// assertUpdateStartsTransaction は、該当する行が無い更新を使い、
// データを残さずに接続の状態だけを確かめます。
func assertUpdateStartsTransaction(t *testing.T) {
	testdb.CreateTables(t, testdb.Open(t), testdb.StudyLogs)
	db := testdb.Open(t)
	inTx := false
	err := db.Callback().Update().Before("gorm:begin_transaction").Register(
		"test:in_tx", func(tx *gorm.DB) {
			_, inTx = tx.Statement.ConnPool.(gorm.TxCommitter)
		})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	err = application.NewStudyLogStore(db).UpdateCompletion(t.Context(), completionLog(1<<62))
	if err != nil {
		t.Fatalf("UpdateCompletion() error = %v", err)
	}
	if !inTx {
		t.Error("トランザクションの外で更新しています")
	}
}

func assertUpdateJoinsTransaction(t *testing.T) {
	e := newEnv(t)
	store := application.NewStudyLogStore(e.tx)
	id := e.log(t, nil)
	rollback := errors.New("取り消し")

	err := gormtx.RunInTx(t.Context(), e.tx, func(ctx context.Context, _ *gorm.DB) error {
		if err := store.UpdateCompletion(ctx, completionLog(id)); err != nil {
			return err
		}

		return rollback
	})

	if !errors.Is(err, rollback) {
		t.Fatalf("RunInTx() error = %v", err)
	}
	if got := e.row(t, id); got.Status != application.StudyLogStatusStudying {
		t.Errorf("status = %v, want studying", got.Status)
	}
}
