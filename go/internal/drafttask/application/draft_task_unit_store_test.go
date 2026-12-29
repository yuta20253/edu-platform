package application_test

import (
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// setupUnitTx は、下書きタスクと単元の関連付けのテーブルを用意したトランザクションを返します。
func setupUnitTx(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.DraftTaskUnits)

	return testdb.Begin(t, db)
}

func newUnits(t *testing.T, tx *gorm.DB, n int) []uint {
	t.Helper()

	subject := testdb.Insert(t, tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	ids := make([]uint, 0, n)
	for range n {
		ids = append(ids, testdb.Insert(t, tx, testdb.Units,
			map[string]any{"course_id": course, "unit_name": "単元"}))
	}

	return ids
}

// linkedUnitIDs は、下書きタスクに関連付いた単元の識別子を昇順で返します。
func linkedUnitIDs(t *testing.T, tx *gorm.DB, draftTaskID uint) []uint {
	t.Helper()

	var ids []uint
	err := tx.Raw("SELECT unit_id FROM draft_task_units WHERE draft_task_id = ? ORDER BY unit_id",
		draftTaskID).Scan(&ids).Error
	if err != nil {
		t.Fatalf("関連付けの取得に失敗しました: %v", err)
	}

	return ids
}

func TestDraftTaskUnitStore_Add(t *testing.T) {
	t.Run("一括作成", func(t *testing.T) {
		tx := setupUnitTx(t)
		store := application.NewDraftTaskUnitStore(tx)
		draftTaskID := newDraftTask(t, tx, newStudent(t, tx), nil)
		units := newUnits(t, tx, 2)

		if err := store.Add(t.Context(), draftTaskID, units); err != nil {
			t.Fatalf("Add() error = %v", err)
		}
		if got := linkedUnitIDs(t, tx, draftTaskID); !slices.Equal(got, units) {
			t.Errorf("関連付け = %v, want %v", got, units)
		}
		if err := store.Add(t.Context(), draftTaskID, units[:1]); err == nil {
			t.Error("重複の Add() error = nil, want error")
		}
	})

	t.Run("空の集合", func(t *testing.T) {
		// 閉じた接続を使い、問い合わせないことを確かめる
		db := testdb.Open(t)
		sqlDB, err := db.DB()
		if err != nil {
			t.Fatalf("接続の取得に失敗しました: %v", err)
		}
		if err = sqlDB.Close(); err != nil {
			t.Fatalf("接続を閉じられませんでした: %v", err)
		}
		store := application.NewDraftTaskUnitStore(db)

		for _, ids := range []application.UnitIDSet{nil, {}} {
			if err = store.Add(t.Context(), 1, ids); err != nil {
				t.Errorf("Add(%v) error = %v, want nil", ids, err)
			}
		}
	})
}

func TestDraftTaskUnitStore_FindUnitIDsByDraftTaskID(t *testing.T) {
	tx := setupUnitTx(t)
	store := application.NewDraftTaskUnitStore(tx)
	owner := newStudent(t, tx)
	linked, empty := newDraftTask(t, tx, owner, nil), newDraftTask(t, tx, owner, nil)
	units := newUnits(t, tx, 2)
	for _, unitID := range units {
		testdb.Insert(t, tx, testdb.DraftTaskUnits,
			map[string]any{"draft_task_id": linked, "unit_id": unitID})
	}

	got, err := store.FindUnitIDsByDraftTaskID(t.Context(), linked)
	slices.Sort(got)
	if err != nil || !slices.Equal(got, application.UnitIDSet(units)) {
		t.Errorf("FindUnitIDsByDraftTaskID() = %v, %v, want %v", got, err, units)
	}

	got, err = store.FindUnitIDsByDraftTaskID(t.Context(), empty)
	if err != nil || len(got) != 0 {
		t.Errorf("関連付けなし = %v, %v, want 空", got, err)
	}

	if _, err = store.FindUnitIDsByDraftTaskID(canceled(), linked); err == nil {
		t.Error("FindUnitIDsByDraftTaskID() error = nil, want error")
	}
}
