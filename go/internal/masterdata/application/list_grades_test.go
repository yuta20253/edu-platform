package application

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestService_ListGradesByHighSchool(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades)
	tx := testdb.Begin(t, db)
	svc := NewService(tx)

	pref := mustInsertPrefecture(t, tx)
	school := mustInsertHighSchool(t, tx, map[string]any{
		"prefecture_id": pref, "name": "高校" + testdb.Unique(t),
	})
	// 年次の昇順でないことを確かめるため、昇順と異なる順で作成する
	g3 := testdb.Insert(t, tx, testdb.Grades, map[string]any{"high_school_id": school, "year": 3})
	g1 := testdb.Insert(t, tx, testdb.Grades, map[string]any{"high_school_id": school, "year": 1})
	gUnknown := testdb.Insert(t, tx, testdb.Grades,
		map[string]any{"high_school_id": school, "year": 8})

	t.Run("年次の昇順で返り、DisplayNameがdisplayNameOfの結果になる", func(t *testing.T) {
		got, err := svc.ListGradesByHighSchool(t.Context(), school)
		if err != nil {
			t.Fatalf("ListGradesByHighSchool() error = %v, want nil", err)
		}

		want := []GradeItem{
			{ID: g1, Year: 1, DisplayName: displayNameOf(1)},
			{ID: g3, Year: 3, DisplayName: displayNameOf(3)},
			{ID: gUnknown, Year: 8, DisplayName: displayNameOf(8)},
		}
		if len(got) != len(want) {
			t.Fatalf("ListGradesByHighSchool() = %+v, want %+v", got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("ListGradesByHighSchool()[%d] = %+v, want %+v", i, got[i], want[i])
			}
		}
	})

	t.Run("存在しない高校の識別子（0を含む）で空スライスを返し、エラーにしない", func(t *testing.T) {
		for _, id := range []uint{0, school + 1_000_000} {
			got, err := svc.ListGradesByHighSchool(t.Context(), id)
			if err != nil || got == nil || len(got) != 0 {
				t.Errorf("ListGradesByHighSchool(%d) = %#v, %v, want 空スライス（非nil）, nil", id, got, err)
			}
		}
	})
}

func TestService_ListGradesByHighSchool_DBError(t *testing.T) {
	db, want := mustClosedDB(t)

	_, err := NewService(db).ListGradesByHighSchool(t.Context(), 1)
	if !errors.Is(err, want) {
		t.Errorf("ListGradesByHighSchool() error = %v, want errors.Isで%vを辿れるエラー", err, want)
	}
}
