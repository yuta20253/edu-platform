package infrastructure_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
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
		schoolA: mustInsertHighSchool(t, tx, pref, "A高校"+u),
		schoolB: mustInsertHighSchool(t, tx, pref, "B高校"+u),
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

func gradeIDs(rows []infrastructure.GradeRow) []uint {
	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}

	return ids
}

func TestFindGradesByHighSchoolID(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades)
	tx := testdb.Begin(t, db)
	f := setupGrades(t, tx)

	tests := []struct {
		name         string
		highSchoolID uint
		want         []uint
	}{
		{name: "high_school_idで絞られる", highSchoolID: f.schoolB, want: []uint{f.b2}},
		{name: "year昇順になる", highSchoolID: f.schoolA, want: []uint{f.a1, f.a2, f.a3}},
		{name: "存在しない高校の識別子で空になる", highSchoolID: 0, want: []uint{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := infrastructure.FindGradesByHighSchoolID(t.Context(), tx, tt.highSchoolID)
			if err != nil {
				t.Fatalf("FindGradesByHighSchoolID() error = %v, want nil", err)
			}
			if ids := gradeIDs(got); !slices.Equal(ids, tt.want) {
				t.Errorf("FindGradesByHighSchoolID(%d) ids = %v, want %v", tt.highSchoolID, ids, tt.want)
			}
		})
	}

	t.Run("他の高校の学年が含まれない", func(t *testing.T) {
		got, err := infrastructure.FindGradesByHighSchoolID(t.Context(), tx, f.schoolA)
		if err != nil {
			t.Fatalf("FindGradesByHighSchoolID() error = %v, want nil", err)
		}
		for _, r := range got {
			if r.HighSchoolID != f.schoolA {
				t.Errorf("FindGradesByHighSchoolID(%d)に他の高校の学年 %+v が含まれます", f.schoolA, r)
			}
		}
	})
}

func TestFindGradesByIDs(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades)
	tx := testdb.Begin(t, db)
	f := setupGrades(t, tx)

	got, err := infrastructure.FindGradesByIDs(t.Context(), tx, []uint{f.a1, f.b2})
	if err != nil {
		t.Fatalf("FindGradesByIDs() error = %v, want nil", err)
	}

	byID := map[uint]infrastructure.GradeRow{}
	for _, r := range got {
		byID[r.ID] = r
	}
	want := map[uint]infrastructure.GradeRow{
		f.a1: {ID: f.a1, HighSchoolID: f.schoolA, Year: 1},
		f.b2: {ID: f.b2, HighSchoolID: f.schoolB, Year: 2},
	}
	if len(got) != len(want) {
		t.Fatalf("FindGradesByIDs() = %+v, want %+v", got, want)
	}
	for id, w := range want {
		if byID[id] != w {
			t.Errorf("FindGradesByIDs()[%d] = %+v, want %+v", id, byID[id], w)
		}
	}
}

func TestFindGradeIDsByYear(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades)
	tx := testdb.Begin(t, db)
	f := setupGrades(t, tx)

	got, err := infrastructure.FindGradeIDsByYear(t.Context(), tx, 2)
	if err != nil {
		t.Fatalf("FindGradeIDsByYear() error = %v, want nil", err)
	}

	// 他のテストの行も見えるため、自分が作った行の有無で確かめる。学校をまたいで返る
	for _, id := range []uint{f.a2, f.b2} {
		if !slices.Contains(got, id) {
			t.Errorf("FindGradeIDsByYear(2) = %v, want %dを含む", got, id)
		}
	}
	for _, id := range []uint{f.a1, f.a3} {
		if slices.Contains(got, id) {
			t.Errorf("FindGradeIDsByYear(2) = %v, want 年次の異なる%dを含まない", got, id)
		}
	}
}

func TestGradeQueries_DBError(t *testing.T) {
	tests := []struct {
		name string
		call func(ctx context.Context, db *gorm.DB) (any, bool, error)
	}{
		{
			name: "FindGradesByHighSchoolID",
			call: func(ctx context.Context, db *gorm.DB) (any, bool, error) {
				got, err := infrastructure.FindGradesByHighSchoolID(ctx, db, 1)
				return got, got == nil, err
			},
		},
		{
			name: "FindGradesByIDs",
			call: func(ctx context.Context, db *gorm.DB) (any, bool, error) {
				got, err := infrastructure.FindGradesByIDs(ctx, db, []uint{1})
				return got, got == nil, err
			},
		},
		{
			name: "FindGradeIDsByYear",
			call: func(ctx context.Context, db *gorm.DB) (any, bool, error) {
				got, err := infrastructure.FindGradeIDsByYear(ctx, db, 1)
				return got, got == nil, err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, want := mustClosedDB(t)

			got, isNil, err := tt.call(t.Context(), db)
			if !isNil || !errors.Is(err, want) || err == want {
				t.Errorf("%s() = %v, %v, want nil, %%wで包んだ%v", tt.name, got, err, want)
			}
		})
	}
}
