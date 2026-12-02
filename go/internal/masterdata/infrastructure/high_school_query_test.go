package infrastructure_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

func mustInsertPrefecture(t *testing.T, tx *gorm.DB) uint {
	t.Helper()

	return testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + testdb.Unique(t)})
}

func mustInsertHighSchool(t *testing.T, tx *gorm.DB, prefectureID uint, name string) uint {
	t.Helper()

	return testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"prefecture_id": prefectureID, "name": name,
	})
}

func highSchoolIDs(rows []infrastructure.HighSchoolRow) []uint {
	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}

	return ids
}

func TestSearchHighSchools(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.HighSchools)
	tx := testdb.Begin(t, db)

	prefA := mustInsertPrefecture(t, tx)
	prefB := mustInsertPrefecture(t, tx)
	u := testdb.Unique(t)
	school := map[string]uint{}
	for _, key := range []string{
		"札幌第一高校", "札幌南高校", "旭川高校", "50%高校", "50X高校", "a_b高校", "axb高校", `a\b高校`, "ab高校",
	} {
		school[key] = mustInsertHighSchool(t, tx, prefA, key+u)
	}
	school["青森高校"] = mustInsertHighSchool(t, tx, prefB, "青森高校"+u)

	allA := []string{
		"札幌第一高校", "札幌南高校", "旭川高校", "50%高校", "50X高校", "a_b高校", "axb高校", `a\b高校`, "ab高校",
	}
	tests := []struct {
		name       string
		prefecture *uint
		keyword    string
		want       []string
	}{
		{name: "都道府県で絞られる", prefecture: &prefB, want: []string{"青森高校"}},
		{name: "prefectureIDがnilのとき0件", prefecture: nil, keyword: u, want: []string{}},
		{name: "keywordが部分一致（前方一致でない）", prefecture: &prefA, keyword: "第一", want: []string{"札幌第一高校"}},
		{name: "空文字のkeywordで絞り込まれない", prefecture: &prefA, want: allA},
		{name: "半角空白のみのkeywordで絞り込まれない", prefecture: &prefA, keyword: "  ", want: allA},
		{name: "全角空白のみのkeywordで絞り込まれない", prefecture: &prefA, keyword: "　 ", want: allA},
		{name: "検索語の%が文字どおりに検索される", prefecture: &prefA, keyword: "50%", want: []string{"50%高校"}},
		{name: "検索語の_が文字どおりに検索される", prefecture: &prefA, keyword: "a_b", want: []string{"a_b高校"}},
		{name: `検索語の\が文字どおりに検索される`, prefecture: &prefA, keyword: `a\b`, want: []string{`a\b高校`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := infrastructure.SearchHighSchools(t.Context(), tx, tt.prefecture, tt.keyword, 20)
			if err != nil {
				t.Fatalf("SearchHighSchools() error = %v, want nil", err)
			}

			gotIDs := highSchoolIDs(got)
			slices.Sort(gotIDs)
			wantIDs := make([]uint, 0, len(tt.want))
			for _, k := range tt.want {
				wantIDs = append(wantIDs, school[k])
			}
			slices.Sort(wantIDs)
			if !slices.Equal(gotIDs, wantIDs) {
				t.Errorf("SearchHighSchools(%q) ids = %v, want %v", tt.keyword, gotIDs, wantIDs)
			}
		})
	}
}

func TestSearchHighSchools_OrderByName(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.HighSchools)
	tx := testdb.Begin(t, db)

	pref := mustInsertPrefecture(t, tx)
	u := testdb.Unique(t)
	c := mustInsertHighSchool(t, tx, pref, "C高校"+u)
	a := mustInsertHighSchool(t, tx, pref, "A高校"+u)
	b := mustInsertHighSchool(t, tx, pref, "B高校"+u)

	got, err := infrastructure.SearchHighSchools(t.Context(), tx, &pref, "", 20)
	if err != nil {
		t.Fatalf("SearchHighSchools() error = %v, want nil", err)
	}
	if ids, want := highSchoolIDs(got), []uint{a, b, c}; !slices.Equal(ids, want) {
		t.Errorf("SearchHighSchools() ids = %v, want %v（name昇順）", ids, want)
	}
}

func TestSearchHighSchools_Limit(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.HighSchools)
	tx := testdb.Begin(t, db)

	pref := mustInsertPrefecture(t, tx)
	u := testdb.Unique(t)
	for i := range 21 {
		mustInsertHighSchool(t, tx, pref, fmt.Sprintf("高校%02d%s", i, u))
	}

	got, err := infrastructure.SearchHighSchools(t.Context(), tx, &pref, "", 20)
	if err != nil {
		t.Fatalf("SearchHighSchools() error = %v, want nil", err)
	}
	if len(got) != 20 {
		t.Errorf("SearchHighSchools()の件数 = %d, want 20（21件登録しlimit=20）", len(got))
	}
}

func TestFindHighSchoolsByIDs(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.HighSchools)
	tx := testdb.Begin(t, db)

	pref := mustInsertPrefecture(t, tx)
	u := testdb.Unique(t)
	code := "S" + u
	withCode := testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"prefecture_id": pref, "name": "札幌高校" + u, "school_code": code, "csv_managed": true,
	})
	withoutCode := mustInsertHighSchool(t, tx, pref, "函館高校"+u)
	mustInsertHighSchool(t, tx, pref, "小樽高校"+u) // 指定しない高校

	got, err := infrastructure.FindHighSchoolsByIDs(t.Context(), tx, []uint{withCode, withoutCode})
	if err != nil {
		t.Fatalf("FindHighSchoolsByIDs() error = %v, want nil", err)
	}

	byID := map[uint]infrastructure.HighSchoolRow{}
	for _, r := range got {
		byID[r.ID] = r
	}
	if len(got) != 2 || len(byID) != 2 {
		t.Fatalf("FindHighSchoolsByIDs() = %+v, want 指定した2件", got)
	}

	w := byID[withCode]
	if w.Name != "札幌高校"+u || w.PrefectureID != pref || w.SchoolCode == nil ||
		*w.SchoolCode != code || !w.CSVManaged {
		t.Errorf("学校コードありの高校 = %+v, want school_code=%q csv_managed=true", w, code)
	}
	wo := byID[withoutCode]
	if wo.SchoolCode != nil || wo.CSVManaged {
		t.Errorf("学校コードなしの高校 = %+v, want school_code=nil csv_managed=false", wo)
	}
}

func TestHighSchoolQueries_DBError(t *testing.T) {
	prefectureID := uint(1)
	tests := []struct {
		name string
		call func(ctx context.Context, db *gorm.DB) ([]infrastructure.HighSchoolRow, error)
	}{
		{
			name: "SearchHighSchools",
			call: func(ctx context.Context, db *gorm.DB) ([]infrastructure.HighSchoolRow, error) {
				return infrastructure.SearchHighSchools(ctx, db, &prefectureID, "高校", 20)
			},
		},
		{
			name: "FindHighSchoolsByIDs",
			call: func(ctx context.Context, db *gorm.DB) ([]infrastructure.HighSchoolRow, error) {
				return infrastructure.FindHighSchoolsByIDs(ctx, db, []uint{1})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, want := mustClosedDB(t)

			got, err := tt.call(t.Context(), db)
			if got != nil || !errors.Is(err, want) || err == want {
				t.Errorf("%s() = %v, %v, want nil, %%wで包んだ%v", tt.name, got, err, want)
			}
		})
	}
}

func TestSearchHighSchools_InCallerTransaction(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.HighSchools)
	errRollback := errors.New("rollback") // fn から返してロールバックさせる

	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, tx *gorm.DB) error {
		pref := mustInsertPrefecture(t, tx)
		id := mustInsertHighSchool(t, tx, pref, "高校"+testdb.Unique(t))

		// 通常の接続 db を渡しても、ctx のトランザクションを使うため未コミットの行が見える
		got, err := infrastructure.SearchHighSchools(ctx, db, &pref, "", 20)
		if err != nil {
			t.Fatalf("SearchHighSchools() error = %v, want nil", err)
		}
		if ids := highSchoolIDs(got); !slices.Equal(ids, []uint{id}) {
			t.Errorf("SearchHighSchools() ids = %v, want トランザクション内で作成した未コミットの行 [%d]", ids, id)
		}

		return errRollback
	})
	if !errors.Is(err, errRollback) {
		t.Fatalf("RunInTx() error = %v, want %v", err, errRollback)
	}
}
