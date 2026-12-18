package infrastructure_test

import (
	"slices"
	"strings"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// mustEnableNoBackslashEscapes は、tx の接続の sql_mode に NO_BACKSLASH_ESCAPES を加えます。
// このモードでは、LIKE の既定のエスケープ文字（バックスラッシュ）が効きません。
// テストの終了時に元の sql_mode へ戻します（接続は接続プールへ返るため）。
func mustEnableNoBackslashEscapes(t *testing.T, tx *gorm.DB) {
	t.Helper()

	var original string
	if err := tx.Raw("SELECT @@SESSION.sql_mode").Scan(&original).Error; err != nil {
		t.Fatalf("sql_modeの取得に失敗しました: %v", err)
	}

	modes := []string{"NO_BACKSLASH_ESCAPES"}
	if original != "" {
		modes = append(modes, original)
	}
	if err := tx.Exec("SET SESSION sql_mode = ?", strings.Join(modes, ",")).Error; err != nil {
		t.Fatalf("sql_modeの設定に失敗しました: %v", err)
	}

	t.Cleanup(func() {
		if err := tx.Exec("SET SESSION sql_mode = ?", original).Error; err != nil {
			t.Errorf("sql_modeを元に戻せませんでした: %v", err)
		}
	})
}

func TestSearchHighSchools_NoBackslashEscapes(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.HighSchools)
	tx := testdb.Begin(t, db)
	mustEnableNoBackslashEscapes(t, tx)

	pref := mustInsertPrefecture(t, tx)
	u := testdb.Unique(t)
	school := map[string]uint{}
	for _, key := range []string{"50%高校", "50X高校", "a_b高校", "axb高校", `a\b高校`, "ab高校", "a!b高校"} {
		school[key] = mustInsertHighSchool(t, tx, pref, key+u)
	}

	tests := []struct {
		keyword string
		want    string
	}{
		{keyword: "50%", want: "50%高校"},
		{keyword: "a_b", want: "a_b高校"},
		{keyword: `a\b`, want: `a\b高校`},
		{keyword: "a!b", want: "a!b高校"},
	}
	for _, tt := range tests {
		t.Run(tt.keyword, func(t *testing.T) {
			got, err := infrastructure.SearchHighSchools(t.Context(), tx, &pref, tt.keyword, 20)
			if err != nil {
				t.Fatalf("SearchHighSchools() error = %v, want nil", err)
			}
			if ids := highSchoolIDs(got); !slices.Equal(ids, []uint{school[tt.want]}) {
				t.Errorf("SearchHighSchools(%q) ids = %v, want [%d]", tt.keyword, ids, school[tt.want])
			}
		})
	}
}

func TestSearchAddresses_NoBackslashEscapes(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)
	tx := testdb.Begin(t, db)
	mustEnableNoBackslashEscapes(t, tx)

	pref := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + testdb.Unique(t)})
	addr := map[string]uint{}
	for _, key := range []string{"50%", "50X", "a_b", "axb", `a\b`, "ab", "a!b"} {
		addr[key] = mustInsertAddress(t, tx, map[string]any{
			"prefecture_id": pref, "city": key + "市", "town": key + "町",
		})
	}

	tests := []struct{ keyword, want string }{
		{keyword: "50%", want: "50%"},
		{keyword: "a_b", want: "a_b"},
		{keyword: `a\b`, want: `a\b`},
		{keyword: "a!b", want: "a!b"},
	}
	for _, tt := range tests {
		t.Run("city "+tt.keyword, func(t *testing.T) {
			got, err := infrastructure.SearchAddresses(t.Context(), tx, pref, tt.keyword, "")
			if err != nil {
				t.Fatalf("SearchAddresses() error = %v, want nil", err)
			}
			if ids := sortedAddressIDs(got); !slices.Equal(ids, []uint{addr[tt.want]}) {
				t.Errorf("SearchAddresses(city=%q) ids = %v, want [%d]", tt.keyword, ids, addr[tt.want])
			}
		})
		t.Run("town "+tt.keyword, func(t *testing.T) {
			got, err := infrastructure.SearchAddresses(t.Context(), tx, pref, "", tt.keyword)
			if err != nil {
				t.Fatalf("SearchAddresses() error = %v, want nil", err)
			}
			if ids := sortedAddressIDs(got); !slices.Equal(ids, []uint{addr[tt.want]}) {
				t.Errorf("SearchAddresses(town=%q) ids = %v, want [%d]", tt.keyword, ids, addr[tt.want])
			}
		})
	}
}
