package application

import (
	"errors"
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// addressFixture は、住所のテストで使う都道府県と住所の識別子です。
type addressFixture struct {
	pref                        uint
	prefName                    string
	chuo, kita, deleted, noPref uint
}

func mustInsertAddress(t *testing.T, tx *gorm.DB, values map[string]any) uint {
	t.Helper()

	values["postal_code"] = "060-0001"

	return testdb.Insert(t, tx, testdb.Addresses, values)
}

func setupAddresses(t *testing.T, tx *gorm.DB) addressFixture {
	t.Helper()

	f := addressFixture{prefName: "北海道" + testdb.Unique(t)}
	f.pref = testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": f.prefName})
	f.chuo = mustInsertAddress(t, tx, map[string]any{
		"prefecture_id": f.pref, "city": "札幌市中央区", "town": "北一条西",
	})
	f.kita = mustInsertAddress(t, tx, map[string]any{
		"prefecture_id": f.pref, "city": "札幌市北区", "town": "北七条西",
	})
	f.deleted = mustInsertAddress(t, tx, map[string]any{
		"prefecture_id": f.pref, "city": "札幌市中央区", "town": "北一条西",
		"deleted_at": time.Now().UTC(),
	})
	f.noPref = mustInsertAddress(t, tx, map[string]any{"city": "所属なし市", "town": nil})

	return f
}

func TestService_FindAddresses(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupAddresses(t, tx)

	got, err := NewService(tx).FindAddresses(t.Context(), []uint{f.chuo, f.deleted, f.noPref})
	if err != nil {
		t.Fatalf("FindAddresses() error = %v, want nil", err)
	}

	byID := map[uint]AddressRef{}
	for _, r := range got {
		byID[r.ID] = r
	}

	t.Run("識別子の集合に一致する住所の属性が返る", func(t *testing.T) {
		if len(got) != 3 {
			t.Fatalf("FindAddresses() = %+v, want 3件", got)
		}
		c := byID[f.chuo]
		if c.PostalCode != "060-0001" || c.City != "札幌市中央区" || c.Town == nil ||
			*c.Town != "北一条西" || c.PrefectureID == nil || *c.PrefectureID != f.pref {
			t.Errorf("FindAddresses()[%d] = %+v, want 札幌市中央区 北一条西 prefecture=%d",
				f.chuo, c, f.pref)
		}
		if _, ok := byID[f.kita]; ok {
			t.Errorf("FindAddresses()に指定していない住所%dが含まれます", f.kita)
		}
	})

	t.Run("都道府県の名称が返る", func(t *testing.T) {
		c := byID[f.chuo]
		if c.PrefectureName == nil || *c.PrefectureName != f.prefName {
			t.Errorf("FindAddresses()[%d].PrefectureName = %v, want %q",
				f.chuo, c.PrefectureName, f.prefName)
		}
	})

	t.Run("PrefectureNameが未設定の住所でnilになる", func(t *testing.T) {
		if r := byID[f.noPref]; r.PrefectureName != nil {
			t.Errorf("FindAddresses()[%d].PrefectureName = %v, want nil", f.noPref, r.PrefectureName)
		}
	})

	t.Run("論理削除済みの住所も返る", func(t *testing.T) {
		if _, ok := byID[f.deleted]; !ok {
			t.Errorf("FindAddresses()に論理削除済みの住所%dが含まれません", f.deleted)
		}
	})

	t.Run("PrefectureIDが未設定の住所でnilになる", func(t *testing.T) {
		r, ok := byID[f.noPref]
		if !ok || r.PrefectureID != nil || r.Town != nil {
			t.Errorf("FindAddresses()[%d] = %+v, want PrefectureID=nil Town=nil", f.noPref, r)
		}
	})
}

func TestService_FindAddresses_EmptyIDs(t *testing.T) {
	db := testdb.Open(t) // このテスト専用の接続。コールバックを他のテストと共有しない
	queries := mustCountQueries(t, db)

	got, err := NewService(db).FindAddresses(t.Context(), nil)
	if err != nil || got == nil || len(got) != 0 || *queries != 0 {
		t.Errorf("FindAddresses(nil) = %#v, %v (queries=%d), want 空スライス, nil (queries=0)",
			got, err, *queries)
	}
}

func candidateIDs(rows []AddressCandidate) []uint {
	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	slices.Sort(ids)

	return ids
}

func sorted(ids ...uint) []uint {
	slices.Sort(ids)

	return ids
}

// candidateCase は、SearchAddressCandidates の絞り込みのテストケースです。
type candidateCase struct {
	name       string
	prefecture uint
	city, town string
	want       []uint
}

func candidateCases(f addressFixture) []candidateCase {
	return []candidateCase{
		{
			name: "都道府県・市区町村・町域で絞り込まれる", prefecture: f.pref, city: "中央", town: "一条",
			want: []uint{f.chuo},
		},
		{
			name: "論理削除済みの住所が返らない", prefecture: f.pref, city: "札幌市中央区", town: "北一条西",
			want: []uint{f.chuo},
		},
		{
			name: "city・townが空文字のとき絞り込まれない", prefecture: f.pref,
			want: sorted(f.chuo, f.kita),
		},
		{
			name: "city・townが空白のみ（全角スペースを含む）のとき絞り込まれない", prefecture: f.pref,
			city: " 　", town: "　", want: sorted(f.chuo, f.kita),
		},
		{name: "prefectureIDが0でもエラーにせず0件", prefecture: 0, want: []uint{}},
	}
}

func TestService_SearchAddressCandidates(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupAddresses(t, tx)
	svc := NewService(tx)

	tests := candidateCases(f)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.SearchAddressCandidates(t.Context(), tt.prefecture, tt.city, tt.town)
			if err != nil {
				t.Fatalf("SearchAddressCandidates() error = %v, want nil", err)
			}
			if ids := candidateIDs(got); !slices.Equal(ids, tt.want) {
				t.Errorf("SearchAddressCandidates(%d, %q, %q) ids = %v, want %v",
					tt.prefecture, tt.city, tt.town, ids, tt.want)
			}
		})
	}

	t.Run("都道府県の名称がPrefectureに入る", func(t *testing.T) {
		got, err := svc.SearchAddressCandidates(t.Context(), f.pref, "札幌市北区", "")
		if err != nil || len(got) != 1 {
			t.Fatalf("SearchAddressCandidates() = %+v, %v, want 1件", got, err)
		}
		c := got[0]
		if c.Prefecture == nil || *c.Prefecture != (PrefectureRef{ID: f.pref, Name: f.prefName}) {
			t.Errorf("Prefecture = %+v, want {%d %s}", c.Prefecture, f.pref, f.prefName)
		}
		if c.PostalCode != "060-0001" || c.City != "札幌市北区" || c.Town == nil || *c.Town != "北七条西" {
			t.Errorf("SearchAddressCandidates() = %+v, want 060-0001 札幌市北区 北七条西", c)
		}
	})

	t.Run("0件のとき空スライス（nilではない）を返す", func(t *testing.T) {
		got, err := svc.SearchAddressCandidates(t.Context(), f.pref, "存在しない市", "")
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("SearchAddressCandidates() = %#v, %v, want 空スライス（非nil）, nil", got, err)
		}
	})
}

func TestService_FindAddresses_DBError(t *testing.T) {
	db, want := mustClosedDB(t)

	_, err := NewService(db).FindAddresses(t.Context(), []uint{1})
	if !errors.Is(err, want) {
		t.Errorf("FindAddresses() error = %v, want errors.Isで%vを辿れるエラー", err, want)
	}
}

func TestService_SearchAddressCandidates_DBError(t *testing.T) {
	db, want := mustClosedDB(t)

	_, err := NewService(db).SearchAddressCandidates(t.Context(), 1, "札幌", "北")
	if !errors.Is(err, want) {
		t.Errorf("SearchAddressCandidates() error = %v, want errors.Isで%vを辿れるエラー", err, want)
	}
}
