package application

import (
	"errors"
	"fmt"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// setupHighSchools は、同じ都道府県に21件の高校を名前の昇順で作り、Service・都道府県・識別子を返します。
func setupHighSchools(t *testing.T) (*Service, uint, []uint) {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.HighSchools)
	tx := testdb.Begin(t, db)

	pref := mustInsertPrefecture(t, tx)
	// 名前の昇順が作成順と一致するよう、連番を名前に含める。名前の一意性は都道府県ごとで足りる
	var ids []uint
	for i := 0; i < 21; i++ {
		ids = append(ids, mustInsertHighSchool(t, tx, map[string]any{
			"prefecture_id": pref, "name": fmt.Sprintf("高校%02d", i), "csv_managed": i == 0,
		}))
	}

	return NewService(tx), pref, ids
}

func TestService_SearchHighSchools(t *testing.T) {
	svc, pref, ids := setupHighSchools(t)

	t.Run("21件該当するとき、名前昇順の先頭20件が返る", func(t *testing.T) {
		got, err := svc.SearchHighSchools(t.Context(), SearchHighSchoolsQuery{PrefectureID: &pref})
		if err != nil {
			t.Fatalf("SearchHighSchools() error = %v, want nil", err)
		}
		if len(got) != 20 {
			t.Fatalf("len(SearchHighSchools()) = %d, want 20", len(got))
		}
		for i, item := range got {
			want := HighSchoolItem{ID: ids[i], Name: fmt.Sprintf("高校%02d", i), CSVManaged: i == 0}
			if item != want {
				t.Errorf("SearchHighSchools()[%d] = %+v, want %+v", i, item, want)
			}
		}
	})
}

func TestService_SearchHighSchools_Conditions(t *testing.T) {
	svc, pref, ids := setupHighSchools(t)

	t.Run("PrefectureIDがnilのとき0件になる", func(t *testing.T) {
		got, err := svc.SearchHighSchools(t.Context(), SearchHighSchoolsQuery{})
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("SearchHighSchools() = %#v, %v, want 空スライス（非nil）, nil", got, err)
		}
	})

	t.Run("Keywordが空文字・空白のみのときも絞り込まれない", func(t *testing.T) {
		for _, keyword := range []string{"", " 　"} {
			got, err := svc.SearchHighSchools(t.Context(), SearchHighSchoolsQuery{
				PrefectureID: &pref, Keyword: keyword,
			})
			if err != nil || len(got) != 20 {
				t.Errorf("SearchHighSchools(Keyword=%q) = %d件, %v, want 20件, nil", keyword, len(got), err)
			}
		}
	})

	t.Run("Keywordで部分一致により絞り込まれる", func(t *testing.T) {
		got, err := svc.SearchHighSchools(t.Context(), SearchHighSchoolsQuery{
			PrefectureID: &pref, Keyword: "高校20",
		})
		if err != nil || len(got) != 1 || got[0].ID != ids[20] {
			t.Errorf("SearchHighSchools() = %+v, %v, want id=%d の1件", got, err, ids[20])
		}
	})

	t.Run("0件のとき空スライス（nilではない）を返す", func(t *testing.T) {
		got, err := svc.SearchHighSchools(t.Context(), SearchHighSchoolsQuery{
			PrefectureID: &pref, Keyword: "存在しない",
		})
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("SearchHighSchools() = %#v, %v, want 空スライス（非nil）, nil", got, err)
		}
	})
}

func TestService_SearchHighSchools_DBError(t *testing.T) {
	db, want := mustClosedDB(t)
	pref := uint(1)

	q := SearchHighSchoolsQuery{PrefectureID: &pref}

	_, err := NewService(db).SearchHighSchools(t.Context(), q)
	if !errors.Is(err, want) {
		t.Errorf("SearchHighSchools() error = %v, want errors.Isで%vを辿れるエラー", err, want)
	}
}
