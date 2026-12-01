package application

import (
	"errors"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// gradeFixture は、高校A（年次3・1・2の順に登録）と高校B（年次2）の学年の識別子です。
type gradeFixture struct {
	schoolA, schoolB uint
	a1, a2, a3, b2   uint
}

func setupGrades(t *testing.T, tx *gorm.DB) gradeFixture {
	t.Helper()

	pref := mustInsertPrefecture(t, tx)
	u := testdb.Unique(t)
	f := gradeFixture{
		schoolA: mustInsertHighSchool(t, tx, map[string]any{"prefecture_id": pref, "name": "A高校" + u}),
		schoolB: mustInsertHighSchool(t, tx, map[string]any{"prefecture_id": pref, "name": "B高校" + u}),
	}
	grade := func(school uint, year int) uint {
		return testdb.Insert(t, tx, testdb.Grades, map[string]any{"high_school_id": school, "year": year})
	}
	f.a3 = grade(f.schoolA, 3)
	f.a1 = grade(f.schoolA, 1)
	f.a2 = grade(f.schoolA, 2)
	f.b2 = grade(f.schoolB, 2)

	return f
}

func TestService_FindGrades(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades)
	tx := testdb.Begin(t, db)
	f := setupGrades(t, tx)

	// 該当しない識別子（0）を含めても、エラーにせず結果に含めない
	got, err := NewService(tx).FindGrades(t.Context(), []uint{f.a1, f.b2, 0})
	if err != nil {
		t.Fatalf("FindGrades() error = %v, want nil", err)
	}

	byID := map[uint]GradeRef{}
	for _, r := range got {
		byID[r.ID] = r
	}

	t.Run("識別子の集合に一致する学年の属性が返る", func(t *testing.T) {
		if len(got) != 2 {
			t.Fatalf("FindGrades() = %+v, want 2件", got)
		}
		if byID[f.a1].Year != 1 || byID[f.b2].Year != 2 {
			t.Errorf("FindGrades() = %+v, want a1の年次1・b2の年次2", got)
		}
	})

	t.Run("DisplayNameが年次から導出される", func(t *testing.T) {
		if byID[f.a1].DisplayName != "高１生" || byID[f.b2].DisplayName != "高２生" {
			t.Errorf("FindGrades() = %+v, want 高１生・高２生", got)
		}
	})

	t.Run("HighSchoolIDが含まれる", func(t *testing.T) {
		if byID[f.a1].HighSchoolID != f.schoolA || byID[f.b2].HighSchoolID != f.schoolB {
			t.Errorf("FindGrades() = %+v, want HighSchoolID %d・%d", got, f.schoolA, f.schoolB)
		}
	})

	t.Run("該当しない識別子が結果に含まれない", func(t *testing.T) {
		// 3つの識別子のうち、実在する2件だけが返る
		if ids, want := keys(byID), sortedIDs(f.a1, f.b2); len(got) != 2 || !slices.Equal(ids, want) {
			t.Errorf("FindGrades([%d %d 0]) ids = %v, want %v", f.a1, f.b2, ids, want)
		}
	})
}

func TestService_FindGrades_EmptyIDs(t *testing.T) {
	db := testdb.Open(t) // このテスト専用の接続。コールバックを他のテストと共有しない
	queries := mustCountQueries(t, db)

	got, err := NewService(db).FindGrades(t.Context(), []uint{})
	if err != nil || got == nil || len(got) != 0 || *queries != 0 {
		t.Errorf("FindGrades([]) = %#v, %v (queries=%d), want 空スライス, nil (queries=0)",
			got, err, *queries)
	}
}

func TestService_FindGradesByHighSchoolID(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades)
	tx := testdb.Begin(t, db)
	f := setupGrades(t, tx)
	svc := NewService(tx)

	got, err := svc.FindGradesByHighSchoolID(t.Context(), f.schoolA)
	if err != nil {
		t.Fatalf("FindGradesByHighSchoolID() error = %v, want nil", err)
	}

	t.Run("年次の昇順で返る", func(t *testing.T) {
		ids := make([]uint, 0, len(got))
		for _, r := range got {
			ids = append(ids, r.ID)
		}
		if want := []uint{f.a1, f.a2, f.a3}; !slices.Equal(ids, want) {
			t.Errorf("FindGradesByHighSchoolID() ids = %v, want %v", ids, want)
		}
	})

	t.Run("DisplayNameが付く", func(t *testing.T) {
		names := make([]string, 0, len(got))
		for _, r := range got {
			names = append(names, r.DisplayName)
		}
		if want := []string{"高１生", "高２生", "高３生"}; !slices.Equal(names, want) {
			t.Errorf("FindGradesByHighSchoolID() DisplayName = %v, want %v", names, want)
		}
	})

	t.Run("存在しない高校の識別子で空スライスを返す", func(t *testing.T) {
		got, err := svc.FindGradesByHighSchoolID(t.Context(), 0)
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("FindGradesByHighSchoolID(0) = %#v, %v, want 空スライス, nil", got, err)
		}
	})
}

func TestService_FindGradeIDsByYear(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades)
	tx := testdb.Begin(t, db)
	f := setupGrades(t, tx)
	svc := NewService(tx)

	got, err := svc.FindGradeIDsByYear(t.Context(), 1)
	if err != nil {
		t.Fatalf("FindGradeIDsByYear(1) error = %v, want nil", err)
	}

	// 他のテストの行も見えるため、自分が作った行の有無で確かめる
	t.Run("指定された年次の学年の識別子が返る", func(t *testing.T) {
		if !slices.Contains(got, f.a1) {
			t.Errorf("FindGradeIDsByYear(1) = %v, want %dを含む", got, f.a1)
		}
		for _, id := range []uint{f.a2, f.a3, f.b2} {
			if slices.Contains(got, id) {
				t.Errorf("FindGradeIDsByYear(1) = %v, want 年次の異なる%dを含まない", got, id)
			}
		}
	})

	t.Run("学校をまたいで同じ年次の学年がすべて返る", func(t *testing.T) {
		got, err := svc.FindGradeIDsByYear(t.Context(), 2)
		if err != nil {
			t.Fatalf("FindGradeIDsByYear(2) error = %v, want nil", err)
		}
		for _, id := range []uint{f.a2, f.b2} {
			if !slices.Contains(got, id) {
				t.Errorf("FindGradeIDsByYear(2) = %v, want %dを含む", got, id)
			}
		}
	})

	t.Run("該当がないとき空スライスを返す", func(t *testing.T) {
		got, err := svc.FindGradeIDsByYear(t.Context(), 987654)
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("FindGradeIDsByYear(987654) = %#v, %v, want 空スライス（非nil）, nil", got, err)
		}
	})
}

func TestService_FindGrades_DBError(t *testing.T) {
	db, want := mustClosedDB(t)

	_, err := NewService(db).FindGrades(t.Context(), []uint{1})
	if !errors.Is(err, want) {
		t.Errorf("FindGrades() error = %v, want %v（包み直さない）", err, want)
	}
}

func TestService_FindGradesByHighSchoolID_DBError(t *testing.T) {
	db, want := mustClosedDB(t)

	_, err := NewService(db).FindGradesByHighSchoolID(t.Context(), 1)
	if !errors.Is(err, want) {
		t.Errorf("FindGradesByHighSchoolID() error = %v, want %v（包み直さない）", err, want)
	}
}

func sortedIDs(ids ...uint) []uint {
	slices.Sort(ids)

	return ids
}
