package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// setupTx は、下書きタスクのテーブルを用意し、テストの終了時に巻き戻すトランザクションを返します。
func setupTx(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.DraftTasks)

	return testdb.Begin(t, db)
}

func newStudent(t *testing.T, tx *gorm.DB) uint {
	t.Helper()

	suffix := testdb.Unique(t)

	return testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": "draft" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
}

func newGoal(t *testing.T, tx *gorm.DB, userID uint) uint {
	t.Helper()

	return testdb.Insert(t, tx, testdb.Goals, map[string]any{"user_id": userID, "title": "目標"})
}

func newDraftTask(t *testing.T, tx *gorm.DB, userID uint, values map[string]any) uint {
	t.Helper()

	row := map[string]any{"user_id": userID, "title": "下書き", "content": "内容"}
	for column, value := range values {
		row[column] = value
	}

	return testdb.Insert(t, tx, testdb.DraftTasks, row)
}

func canceled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	return ctx
}

func TestDraftTaskStore_FindByIDAndUserID(t *testing.T) {
	tx := setupTx(t)
	store := application.NewDraftTaskStore(tx)
	owner, other := newStudent(t, tx), newStudent(t, tx)
	goalID := newGoal(t, tx, owner)

	t.Run("本人の下書き", func(t *testing.T) {
		id := newDraftTask(t, tx, owner, map[string]any{
			"goal_id": goalID, "priority": 4, "due_date": "2026-12-31", "memo": "メモ",
		})

		got, err := store.FindByIDAndUserID(t.Context(), id, owner)
		if err != nil {
			t.Fatalf("FindByIDAndUserID() error = %v", err)
		}
		if got.ID != id || got.UserID != owner || got.GoalID == nil || *got.GoalID != goalID ||
			got.Title != "下書き" || got.Content != "内容" ||
			got.Priority != application.DraftTaskPriorityHigh ||
			got.DueDate.String() != "2026/12/31" || got.Memo == nil || *got.Memo != "メモ" {
			t.Errorf("FindByIDAndUserID() = %+v", got)
		}
	})

	t.Run("他の生徒の下書き", func(t *testing.T) {
		id := newDraftTask(t, tx, owner, nil)

		for name, ids := range map[string][2]uint{
			"他の生徒": {id, other}, "存在しない": {0, owner},
		} {
			_, err := store.FindByIDAndUserID(t.Context(), ids[0], ids[1])
			if !errors.Is(err, application.ErrDraftTaskNotFound) {
				t.Errorf("%s: error = %v, want ErrDraftTaskNotFound", name, err)
			}
		}
	})

	t.Run("論理削除済み", func(t *testing.T) {
		id := newDraftTask(t, tx, owner, map[string]any{"deleted_at": time.Now().UTC()})

		got, err := store.FindByIDAndUserID(t.Context(), id, owner)
		if err != nil || got.ID != id || got.DeletedAt == nil {
			t.Errorf("FindByIDAndUserID() = %+v, %v, want 削除済みの行", got, err)
		}
	})

	t.Run("問い合わせの失敗", func(t *testing.T) {
		_, err := store.FindByIDAndUserID(canceled(), 1, owner)
		if err == nil || errors.Is(err, application.ErrDraftTaskNotFound) {
			t.Errorf("error = %v, want 問い合わせのエラー", err)
		}
	})
}

// draftTaskRow は、draft_tasks の行の値です。
type draftTaskRow struct {
	GoalID        *uint
	Priority      int
	Status        int
	EstimatedTime *int
	Memo          *string
	CompletedAt   *time.Time
	DeletedAt     *time.Time
}

// createAndRead は、draftTask を作成して、保存された行を返します。
func createAndRead(t *testing.T, tx *gorm.DB, draftTask *application.DraftTask) draftTaskRow {
	t.Helper()

	if err := application.NewDraftTaskStore(tx).Create(t.Context(), draftTask); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	var row draftTaskRow
	err := tx.Raw("SELECT * FROM draft_tasks WHERE id = ?", draftTask.ID).Scan(&row).Error
	if err != nil {
		t.Fatalf("行の取得に失敗しました: %v", err)
	}

	return row
}

func TestDraftTaskStore_Create(t *testing.T) {
	tx := setupTx(t)
	owner := newStudent(t, tx)
	goalID := newGoal(t, tx, owner)
	build := func() *application.DraftTask {
		return &application.DraftTask{
			UserID: owner, GoalID: &goalID, Title: "下書き", Content: "内容",
			Priority: application.DraftTaskPriorityVeryHigh,
		}
	}

	t.Run("目標とメモ", func(t *testing.T) {
		row := createAndRead(t, tx, build())
		if row.GoalID == nil || *row.GoalID != goalID || row.Memo != nil {
			t.Errorf("goal_id = %v, memo = %v", row.GoalID, row.Memo)
		}

		withMemo := build()
		memo := ""
		withMemo.Memo = &memo
		if row = createAndRead(t, tx, withMemo); row.Memo == nil || *row.Memo != "" {
			t.Errorf("memo = %v, want 空文字列", row.Memo)
		}
	})

	t.Run("初期値", func(t *testing.T) {
		draftTask := build()
		now, minutes := time.Now().UTC(), 30
		draftTask.Status = application.DraftTaskStatusCompleted
		draftTask.EstimatedTime = &minutes
		draftTask.CompletedAt, draftTask.DeletedAt = &now, &now

		row := createAndRead(t, tx, draftTask)
		if row.Status != 0 || row.EstimatedTime == nil || *row.EstimatedTime != 0 ||
			row.CompletedAt != nil || row.DeletedAt != nil {
			t.Errorf("行 = %+v, want status=0・estimated_time=0・completed_at と deleted_at が NULL", row)
		}
	})

	t.Run("優先度", func(t *testing.T) {
		if row := createAndRead(t, tx, build()); row.Priority != 5 {
			t.Errorf("priority = %d, want 5", row.Priority)
		}
	})

	t.Run("書き込みの失敗", func(t *testing.T) {
		if err := application.NewDraftTaskStore(tx).Create(canceled(), build()); err == nil {
			t.Error("Create() error = nil, want error")
		}
	})
}
