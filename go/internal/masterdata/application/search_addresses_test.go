package application

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func addressItemIDs(items []AddressItem) []uint {
	ids := make([]uint, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	slices.Sort(ids)

	return ids
}

// setupSearchAddresses は、setupAddresses の住所に、町域が未設定の住所を加えて返します。
func setupSearchAddresses(t *testing.T) (*Service, addressFixture, uint) {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	f := setupAddresses(t, tx)
	noTown := mustInsertAddress(t, tx, map[string]any{
		"prefecture_id": f.pref, "city": "町域なし市", "town": nil,
	})

	return NewService(tx), f, noTown
}

func TestService_SearchAddresses(t *testing.T) {
	svc, f, noTown := setupSearchAddresses(t)

	t.Run("都道府県・市区町村・町域が検索へ渡り、一致する住所がAddressItemとして返る", func(t *testing.T) {
		got, err := svc.SearchAddresses(t.Context(), SearchAddressesQuery{
			PrefectureID: f.pref, City: "中央", Town: "一条",
		})
		if err != nil {
			t.Fatalf("SearchAddresses() error = %v, want nil", err)
		}

		// 論理削除済みの同名住所は含まれない
		if len(got) != 1 {
			t.Fatalf("SearchAddresses() = %+v, want 1件", got)
		}
		item := got[0]
		if item.ID != f.chuo || item.PostalCode != "060-0001" || item.City != "札幌市中央区" ||
			item.Town == nil || *item.Town != "北一条西" {
			t.Errorf("SearchAddresses()[0] = %+v, want 札幌市中央区 北一条西 id=%d", item, f.chuo)
		}
		if item.Prefecture == nil || *item.Prefecture != (PrefectureItem{ID: f.pref, Name: f.prefName}) {
			t.Errorf("Prefecture = %+v, want {%d %s}", item.Prefecture, f.pref, f.prefName)
		}
	})

	t.Run("City・Townが空文字のときも絞り込まれない", func(t *testing.T) {
		got, err := svc.SearchAddresses(t.Context(), SearchAddressesQuery{PrefectureID: f.pref})
		if err != nil {
			t.Fatalf("SearchAddresses() error = %v, want nil", err)
		}

		want := sorted(f.chuo, f.kita, noTown)
		if ids := addressItemIDs(got); !slices.Equal(ids, want) {
			t.Errorf("SearchAddresses() ids = %v, want %v", ids, want)
		}
	})
}

func TestService_SearchAddresses_NullTownAndNoMatch(t *testing.T) {
	svc, f, noTown := setupSearchAddresses(t)

	t.Run("Townが未設定（NULL）の住所でTownがnilになる", func(t *testing.T) {
		got, err := svc.SearchAddresses(t.Context(), SearchAddressesQuery{
			PrefectureID: f.pref, City: "町域なし市",
		})
		if err != nil || len(got) != 1 {
			t.Fatalf("SearchAddresses() = %+v, %v, want 1件", got, err)
		}
		if got[0].ID != noTown || got[0].Town != nil {
			t.Errorf("SearchAddresses()[0] = %+v, want id=%d Town=nil", got[0], noTown)
		}
	})

	t.Run("該当なしのとき空スライス（nilではない）を返し、エラーにしない", func(t *testing.T) {
		got, err := svc.SearchAddresses(t.Context(), SearchAddressesQuery{
			PrefectureID: f.pref, City: "存在しない市",
		})
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("SearchAddresses() = %#v, %v, want 空スライス（非nil）, nil", got, err)
		}
	})
}

func TestService_SearchAddresses_DBError(t *testing.T) {
	db, want := mustClosedDB(t)

	_, err := NewService(db).SearchAddresses(t.Context(), SearchAddressesQuery{PrefectureID: 1})
	if !errors.Is(err, want) {
		t.Errorf("SearchAddresses() error = %v, want errors.Isで%vを辿れるエラー", err, want)
	}
}

func TestToAddressItem(t *testing.T) {
	town := "北一条西"
	prefID := uint(3)
	prefName := "北海道"

	tests := []struct {
		name string
		row  infrastructure.AddressWithPrefectureRow
		want AddressItem
	}{
		{
			name: "都道府県があればPrefectureに入る",
			row: infrastructure.AddressWithPrefectureRow{
				ID: 1, PostalCode: "060-0001", City: "札幌市", Town: &town,
				PrefectureID: &prefID, PrefectureName: &prefName,
			},
			want: AddressItem{
				ID: 1, PostalCode: "060-0001", City: "札幌市", Town: &town,
				Prefecture: &PrefectureItem{ID: 3, Name: "北海道"},
			},
		},
		{
			name: "PrefectureNameがnilの行でPrefectureがnilになる",
			row: infrastructure.AddressWithPrefectureRow{
				ID: 2, PostalCode: "060-0002", City: "所属なし市",
			},
			want: AddressItem{ID: 2, PostalCode: "060-0002", City: "所属なし市"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := toAddressItem(tt.row); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("toAddressItem() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
