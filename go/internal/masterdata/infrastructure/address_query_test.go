package infrastructure_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// addressFixture は、住所の検索のテストで使う都道府県と住所の識別子です。
type addressFixture struct {
	prefA, prefB uint
	prefAName    string
	addr         map[string]uint
}

func mustInsertAddress(t *testing.T, tx *gorm.DB, values map[string]any) uint {
	t.Helper()

	if _, ok := values["postal_code"]; !ok {
		values["postal_code"] = "000-0000"
	}

	return testdb.Insert(t, tx, testdb.Addresses, values)
}

func setupAddresses(t *testing.T, tx *gorm.DB) addressFixture {
	t.Helper()

	f := addressFixture{prefAName: "北海道" + testdb.Unique(t), addr: map[string]uint{}}
	f.prefA = testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": f.prefAName})
	f.prefB = testdb.Insert(t, tx, testdb.Prefectures,
		map[string]any{"name": "青森県" + testdb.Unique(t)})

	rows := []struct {
		key  string
		pref uint
		city string
		town any
	}{
		{"sapporo1", f.prefA, "札幌市中央区", "北一条西"},
		{"sapporo2", f.prefA, "札幌市北区", "北七条西"},
		{"chuo2", f.prefA, "札幌市中央区", "南一条西"},
		{"pct", f.prefA, "50%市", nil},
		{"pctx", f.prefA, "50X市", nil},
		{"us", f.prefA, "a_b市", nil},
		{"usx", f.prefA, "axb市", nil},
		{"bs", f.prefA, `a\b市`, nil},
		{"bsx", f.prefA, "ab市", nil},
		{"spaced", f.prefA, "旭川市 東光", nil},
		{"unspaced", f.prefA, "旭川市東光", nil},
		{"townspaced", f.prefA, "旭川市", "旭川 東光町"},
		{"townunspaced", f.prefA, "旭川市", "旭川東光町"},
		{"other", f.prefB, "札幌市中央区", "北一条西"},
	}
	for _, r := range rows {
		f.addr[r.key] = mustInsertAddress(t, tx, map[string]any{
			"prefecture_id": r.pref, "city": r.city, "town": r.town,
		})
	}
	f.addr["deleted"] = mustInsertAddress(t, tx, map[string]any{
		"prefecture_id": f.prefA, "city": "札幌市中央区", "town": "北一条西",
		"deleted_at": time.Now().UTC(),
	})

	return f
}

func (f addressFixture) ids(keys ...string) []uint {
	ids := make([]uint, 0, len(keys))
	for _, k := range keys {
		ids = append(ids, f.addr[k])
	}
	slices.Sort(ids)

	return ids
}

func sortedAddressIDs(rows []infrastructure.AddressWithPrefectureRow) []uint {
	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	slices.Sort(ids)

	return ids
}

func TestSearchAddresses(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupAddresses(t, tx)

	allA := []string{
		"sapporo1", "sapporo2", "chuo2", "pct", "pctx", "us", "usx", "bs", "bsx", "spaced", "unspaced",
		"townspaced", "townunspaced",
	}
	tests := []struct {
		name       string
		prefecture uint
		city, town string
		want       []string
	}{
		{name: "都道府県で絞られる", prefecture: f.prefB, want: []string{"other"}},
		{
			name: "cityが部分一致（前方一致でない）", prefecture: f.prefA, city: "中央",
			want: []string{"sapporo1", "chuo2"},
		},
		{name: "townが部分一致", prefecture: f.prefA, town: "一条", want: []string{"sapporo1", "chuo2"}},
		{name: "cityとtownが同時に効く", prefecture: f.prefA, city: "中央", town: "北", want: []string{"sapporo1"}},
		{name: "空文字のcity・townで絞り込まれない", prefecture: f.prefA, want: allA},
		{name: "半角空白のみのcity・townで絞り込まれない", prefecture: f.prefA, city: " ", town: "  ", want: allA},
		{name: "全角空白のみのcity・townで絞り込まれない", prefecture: f.prefA, city: "　", town: " 　", want: allA},
		{
			name: "前後に空白を含む検索語は空白を除かずに使われる", prefecture: f.prefA, city: " 東光",
			want: []string{"spaced"},
		},
		{
			name: "townも前後に空白を含む検索語は空白を除かずに使われる", prefecture: f.prefA, town: " 東光",
			want: []string{"townspaced"},
		},
		{
			name: "論理削除済みの住所が返らない", prefecture: f.prefA, city: "札幌市中央区", town: "北一条西",
			want: []string{"sapporo1"},
		},
		{name: "該当なしのとき空のスライス", prefecture: f.prefA, city: "存在しない市", want: []string{}},
		{name: "検索語の%が文字どおりに検索される", prefecture: f.prefA, city: "50%", want: []string{"pct"}},
		{name: "検索語の_が文字どおりに検索される", prefecture: f.prefA, city: "a_b", want: []string{"us"}},
		{name: `検索語の\が文字どおりに検索される`, prefecture: f.prefA, city: `a\b`, want: []string{"bs"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := infrastructure.SearchAddresses(t.Context(), tx, tt.prefecture, tt.city, tt.town)
			if err != nil {
				t.Fatalf("SearchAddresses() error = %v, want nil", err)
			}
			if ids, want := sortedAddressIDs(got), f.ids(tt.want...); !slices.Equal(ids, want) {
				t.Errorf("SearchAddresses(%q, %q) ids = %v, want %v", tt.city, tt.town, ids, want)
			}
		})
	}
}

func TestSearchAddresses_NoMatch(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupAddresses(t, tx)

	t.Run("該当なしのとき戻り値がnilではなく空のスライス", func(t *testing.T) {
		got, err := infrastructure.SearchAddresses(t.Context(), tx, f.prefA, "存在しない市", "")
		if err != nil {
			t.Fatalf("SearchAddresses() error = %v, want nil", err)
		}
		if got == nil || len(got) != 0 {
			t.Errorf("SearchAddresses() = %#v, want 空のスライス（nilでない）", got)
		}
	})
}

func TestSearchAddresses_PrefectureName(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupAddresses(t, tx)

	got, err := infrastructure.SearchAddresses(t.Context(), tx, f.prefA, "札幌市北区", "")
	if err != nil {
		t.Fatalf("SearchAddresses() error = %v, want nil", err)
	}
	if len(got) != 1 {
		t.Fatalf("SearchAddresses() = %+v, want 1件", got)
	}

	r := got[0]
	if r.PrefectureName == nil || *r.PrefectureName != f.prefAName {
		t.Errorf("PrefectureName = %v, want %q", r.PrefectureName, f.prefAName)
	}
	if r.PrefectureID == nil || *r.PrefectureID != f.prefA {
		t.Errorf("PrefectureID = %v, want %d", r.PrefectureID, f.prefA)
	}
	if r.City != "札幌市北区" || r.Town == nil || *r.Town != "北七条西" || r.PostalCode != "000-0000" {
		t.Errorf("SearchAddresses() = %+v, want 札幌市北区 北七条西 000-0000", r)
	}
}

func TestFindAddressesByIDs(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupAddresses(t, tx)

	ids := f.ids("sapporo1", "deleted", "other")
	got, err := infrastructure.FindAddressesByIDs(t.Context(), tx, ids)
	if err != nil {
		t.Fatalf("FindAddressesByIDs() error = %v, want nil", err)
	}

	gotIDs := make([]uint, 0, len(got))
	for _, r := range got {
		gotIDs = append(gotIDs, r.ID)
	}
	slices.Sort(gotIDs)

	// id IN で絞られ（sapporo2 等は含まれない）、論理削除済み（deleted）も返る
	if !slices.Equal(gotIDs, ids) {
		t.Errorf("FindAddressesByIDs() ids = %v, want %v", gotIDs, ids)
	}
}

func TestFindAddressesByIDs_PrefectureName(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupAddresses(t, tx)
	noPref := mustInsertAddress(t, tx, map[string]any{"city": "所属なし市"})

	got, err := infrastructure.FindAddressesByIDs(t.Context(), tx, []uint{f.addr["sapporo1"], noPref})
	if err != nil {
		t.Fatalf("FindAddressesByIDs() error = %v, want nil", err)
	}

	byID := map[uint]infrastructure.AddressWithPrefectureRow{}
	for _, r := range got {
		byID[r.ID] = r
	}

	t.Run("都道府県の識別子と名称が返る", func(t *testing.T) {
		r := byID[f.addr["sapporo1"]]
		if r.PrefectureID == nil || *r.PrefectureID != f.prefA ||
			r.PrefectureName == nil || *r.PrefectureName != f.prefAName {
			t.Errorf("FindAddressesByIDs()[sapporo1] = %+v, want PrefectureID=%d PrefectureName=%q",
				r, f.prefA, f.prefAName)
		}
	})

	t.Run("都道府県が未設定の住所も返り、識別子も名称もnilになる", func(t *testing.T) {
		r, ok := byID[noPref]
		if !ok || r.PrefectureID != nil || r.PrefectureName != nil {
			t.Errorf(
				"FindAddressesByIDs()[noPref] = %+v (found=%v), want PrefectureID=nil PrefectureName=nil",
				r, ok)
		}
	})
}

func TestAddressQueries_DBError(t *testing.T) {
	mustFailWithWrappedError(t, "SearchAddresses",
		func(ctx context.Context, db *gorm.DB) ([]infrastructure.AddressWithPrefectureRow, error) {
			return infrastructure.SearchAddresses(ctx, db, 1, "札幌", "北")
		})
	mustFailWithWrappedError(t, "FindAddressesByIDs",
		func(ctx context.Context, db *gorm.DB) ([]infrastructure.AddressWithPrefectureRow, error) {
			return infrastructure.FindAddressesByIDs(ctx, db, []uint{1})
		})
}

func TestSearchAddresses_OrdersByID(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupAddresses(t, tx)

	var sqls []string
	err := tx.Callback().Query().After("gorm:query").Register("test:capture_sql", func(d *gorm.DB) {
		sqls = append(sqls, d.Statement.SQL.String())
	})
	if err != nil {
		t.Fatalf("コールバックの登録に失敗しました: %v", err)
	}

	rows, err := infrastructure.SearchAddresses(context.Background(), tx, f.prefA, "", "")
	if err != nil {
		t.Fatalf("SearchAddresses() error = %v", err)
	}

	if len(sqls) != 1 || !strings.Contains(sqls[0], "ORDER BY addresses.id") {
		t.Errorf("発行したSQL = %v, want ORDER BY addresses.id を含む1件", sqls)
	}
	if !slices.IsSorted(idsOf(rows)) {
		t.Errorf("結果のid = %v, want idの昇順", idsOf(rows))
	}
}

func idsOf(rows []infrastructure.AddressWithPrefectureRow) []uint {
	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}

	return ids
}
