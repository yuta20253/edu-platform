package application

import (
	"errors"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// mustCountQueries は、db（このテスト専用の接続）で発行されたクエリの件数を数えるコールバックを登録します。
func mustCountQueries(t *testing.T, db *gorm.DB) *int {
	t.Helper()

	var queries int
	err := db.Callback().Query().Before("gorm:query").
		Register("test:count_queries", func(*gorm.DB) { queries++ })
	if err != nil {
		t.Fatalf("コールバックの登録に失敗しました: %v", err)
	}

	return &queries
}

// mustClosedDB は、sql.DB を閉じた専用の接続と、その接続へ直接クエリを発行して得たエラーを返します。
func mustClosedDB(t *testing.T) (*gorm.DB, error) {
	t.Helper()

	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("接続の取得に失敗しました: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}

	var n int
	want := db.Raw("SELECT 1").Scan(&n).Error
	if want == nil {
		t.Fatal("閉じた接続へのクエリがエラーになりません")
	}

	return db, want
}

func mustInsertHighSchool(t *testing.T, tx *gorm.DB, values map[string]any) uint {
	t.Helper()

	return testdb.Insert(t, tx, testdb.HighSchools, values)
}

func mustInsertPrefecture(t *testing.T, tx *gorm.DB) uint {
	t.Helper()

	return testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + testdb.Unique(t)})
}

func TestService_FindHighSchools(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.HighSchools)
	tx := testdb.Begin(t, db)

	pref := mustInsertPrefecture(t, tx)
	u := testdb.Unique(t)
	code := "S" + u
	withCode := mustInsertHighSchool(t, tx, map[string]any{
		"prefecture_id": pref, "name": "札幌高校" + u, "school_code": code, "csv_managed": true,
	})
	withoutCode := mustInsertHighSchool(t, tx, map[string]any{
		"prefecture_id": pref, "name": "函館高校" + u,
	})
	other := mustInsertHighSchool(t, tx, map[string]any{"prefecture_id": pref, "name": "小樽高校" + u})

	// 該当しない識別子（0）を含めても、エラーにせず結果に含めない
	got, err := NewService(tx).FindHighSchools(t.Context(), []uint{withCode, withoutCode, 0})
	if err != nil {
		t.Fatalf("FindHighSchools() error = %v, want nil", err)
	}

	byID := map[uint]HighSchoolRef{}
	for _, r := range got {
		byID[r.ID] = r
	}

	t.Run("識別子の集合に一致する高校の属性が返る", func(t *testing.T) {
		if len(got) != 2 {
			t.Fatalf("FindHighSchools() = %+v, want 2件", got)
		}
		w := byID[withCode]
		if w.Name != "札幌高校"+u || w.PrefectureID != pref || !w.CSVManaged {
			t.Errorf("FindHighSchools()[%d] = %+v, want 札幌高校 csv_managed=true", withCode, w)
		}
		if _, ok := byID[other]; ok {
			t.Errorf("FindHighSchools()に指定していない高校%dが含まれます", other)
		}
	})

	t.Run("SchoolCodeが含まれ、未設定の高校でnilになる", func(t *testing.T) {
		if c := byID[withCode].SchoolCode; c == nil || *c != code {
			t.Errorf("SchoolCode = %v, want %q", c, code)
		}
		if c := byID[withoutCode].SchoolCode; c != nil {
			t.Errorf("SchoolCode = %q, want nil", *c)
		}
	})

	t.Run("該当しない識別子が結果に含まれない", func(t *testing.T) {
		// 3つの識別子のうち、実在する2件だけが返る
		_, hasWithCode := byID[withCode]
		_, hasWithoutCode := byID[withoutCode]
		if len(got) != 2 || !hasWithCode || !hasWithoutCode {
			t.Errorf("FindHighSchools([%d %d 0]) ids = %v, want 実在する%d・%dの2件のみ",
				withCode, withoutCode, keys(byID), withCode, withoutCode)
		}
	})
}

func keys[V any](m map[uint]V) []uint {
	ids := make([]uint, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)

	return ids
}

func TestService_FindHighSchools_EmptyIDs(t *testing.T) {
	db := testdb.Open(t) // このテスト専用の接続。コールバックを他のテストと共有しない
	queries := mustCountQueries(t, db)

	got, err := NewService(db).FindHighSchools(t.Context(), nil)
	if err != nil || got == nil || len(got) != 0 || *queries != 0 {
		t.Errorf("FindHighSchools(nil) = %#v, %v (queries=%d), want 空スライス, nil (queries=0)",
			got, err, *queries)
	}
}

func TestService_FindHighSchools_DBError(t *testing.T) {
	db, want := mustClosedDB(t)

	_, err := NewService(db).FindHighSchools(t.Context(), []uint{1})
	if !errors.Is(err, want) {
		t.Errorf("FindHighSchools() error = %v, want errors.Isで%vを辿れるエラー", err, want)
	}
}
