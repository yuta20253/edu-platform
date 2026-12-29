package contextadapter_test

import (
	"cmp"
	"slices"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestUnitDirectory_FindUnitsByIDs(t *testing.T) {
	t.Run("空のid", func(t *testing.T) {
		// 閉じた接続を使い、問い合わせないことを確かめる
		db := testdb.Open(t)
		sqlDB, err := db.DB()
		if err != nil {
			t.Fatalf("接続の取得に失敗しました: %v", err)
		}
		if err = sqlDB.Close(); err != nil {
			t.Fatalf("接続を閉じられませんでした: %v", err)
		}
		directory := contextadapter.NewUnitDirectory(curriculum.NewContext(db, nil))

		for _, ids := range [][]uint{nil, {}} {
			got, findErr := directory.FindUnitsByIDs(t.Context(), ids)
			if findErr != nil || len(got) != 0 {
				t.Errorf("FindUnitsByIDs(%v) = %v, %v, want 空", ids, got, findErr)
			}
		}
		if _, err = directory.FindUnitsByIDs(t.Context(), []uint{1}); err == nil {
			t.Error("閉じた接続の FindUnitsByIDs() error = nil, want error")
		}
	})

	t.Run("変換", func(t *testing.T) {
		db := testdb.Open(t)
		testdb.CreateTables(t, db, testdb.Units)
		tx := testdb.Begin(t, db)
		subject := testdb.Insert(t, tx, testdb.Subjects,
			map[string]any{"name": "教科" + testdb.Unique(t)})
		course := testdb.Insert(t, tx, testdb.Courses,
			map[string]any{"subject_id": subject, "level_number": 3, "level_name": "応用"})
		unit := testdb.Insert(t, tx, testdb.Units,
			map[string]any{"course_id": course, "unit_name": "方程式"})
		deleted := testdb.Insert(t, tx, testdb.Units, map[string]any{
			"course_id": course, "unit_name": "削除済み", "deleted_at": time.Now().UTC(),
		})
		directory := contextadapter.NewUnitDirectory(curriculum.NewContext(tx, nil))

		got, err := directory.FindUnitsByIDs(t.Context(), []uint{unit, deleted})
		if err != nil {
			t.Fatalf("FindUnitsByIDs() error = %v", err)
		}

		want := []application.UnitRef{
			{
				ID: unit, CourseID: course, UnitName: "方程式",
				CourseLevelNumber: 3, CourseLevelName: "応用",
			},
			{
				ID: deleted, CourseID: course, UnitName: "削除済み",
				CourseLevelNumber: 3, CourseLevelName: "応用",
			},
		}
		slices.SortFunc(got, func(a, b application.UnitRef) int { return cmp.Compare(a.ID, b.ID) })
		if !slices.Equal(got, want) {
			t.Errorf("FindUnitsByIDs() = %+v, want %+v", got, want)
		}
	})
}
