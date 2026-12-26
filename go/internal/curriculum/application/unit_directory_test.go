package application_test

import (
	"errors"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// unitFixture は、コースに2つの単元を持つデータです。
type unitFixture struct {
	tx            *gorm.DB
	svc           *application.Service
	course        uint
	first, second uint
}

func newUnitFixture(t *testing.T) unitFixture {
	t.Helper()

	tx := setupTx(t)
	f := unitFixture{tx: tx, svc: application.NewService(tx)}
	f.course = insertCourse(t, tx, insertSubject(t, tx, "数学"+testdb.Unique(t)), map[string]any{
		"level_number": 2, "level_name": "標準",
	})
	f.first = insertUnit(t, tx, f.course, map[string]any{"unit_name": "方程式"})
	f.second = insertUnit(t, tx, f.course, deletedNow())

	return f
}

func TestExistsAllUnits(t *testing.T) {
	f := newUnitFixture(t)

	assertExists := func(t *testing.T, ids []uint, want bool) {
		t.Helper()

		got, err := f.svc.ExistsAllUnits(t.Context(), ids)
		if err != nil || got != want {
			t.Errorf("ExistsAllUnits(%v) = %v, %v, want %v", ids, got, err, want)
		}
	}

	t.Run("受け取った件数と該当件数が一致すれば真を返すこと", func(t *testing.T) {
		assertExists(t, []uint{f.first, f.second}, true)
	})
	t.Run("一致しなければ偽を返すこと", func(t *testing.T) {
		assertExists(t, []uint{f.first, f.second + 1000}, false)
	})
	t.Run("空の集合で真を返すこと", func(t *testing.T) {
		assertExists(t, nil, true)
		assertExists(t, []uint{}, true)
	})
}

func TestFindUnitsByIDs(t *testing.T) {
	f := newUnitFixture(t)

	t.Run("単元の情報にコースのレベル番号・レベル名が含まれること", func(t *testing.T) {
		got, err := f.svc.FindUnitsByIDs(t.Context(), []uint{f.first})
		want := application.UnitInfo{
			ID: f.first, CourseID: f.course, UnitName: "方程式",
			CourseLevelNumber: 2, CourseLevelName: "標準",
		}
		if err != nil || len(got) != 1 || got[0] != want {
			t.Errorf("FindUnitsByIDs() = %+v, %v, want %+v", got, err, want)
		}
	})

	t.Run("存在しない識別子を含む場合、存在するものだけが返ること", func(t *testing.T) {
		got, err := f.svc.FindUnitsByIDs(t.Context(), []uint{f.first, f.second + 1000})
		if err != nil || len(got) != 1 || got[0].ID != f.first {
			t.Errorf("FindUnitsByIDs() = %+v, %v, want id=%d の1件", got, err, f.first)
		}

		got, err = f.svc.FindUnitsByIDs(t.Context(), []uint{})
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("FindUnitsByIDs(空) = %#v, %v, want 空のスライス", got, err)
		}
	})
}

func TestUnitDirectoryError(t *testing.T) {
	db, want := mustClosedDB(t)
	svc := application.NewService(db)

	if _, err := svc.ExistsAllUnits(t.Context(), []uint{1}); !errors.Is(err, want) {
		t.Errorf("ExistsAllUnits() error = %v, want %v", err, want)
	}
	if _, err := svc.FindUnitsByIDs(t.Context(), []uint{1}); !errors.Is(err, want) {
		t.Errorf("FindUnitsByIDs() error = %v, want %v", err, want)
	}
}
