package infrastructure_test

import (
	"errors"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestFindAllPrefectures(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Prefectures)
	tx := testdb.Begin(t, db)

	want := map[uint]string{}
	for _, name := range []string{"北海道", "沖縄県"} {
		name += testdb.Unique(t)
		want[testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": name})] = name
	}

	got, err := infrastructure.FindAllPrefectures(t.Context(), tx)
	if err != nil {
		t.Fatalf("FindAllPrefectures() error = %v, want nil", err)
	}

	// 他のテストの行も見えるため、自分が作った行が含まれることで確かめる
	found := map[uint]string{}
	for _, p := range got {
		if _, ok := want[p.ID]; ok {
			found[p.ID] = p.Name
		}
	}
	for id, name := range want {
		if found[id] != name {
			t.Errorf("FindAllPrefectures()にid=%d name=%qが含まれません（got name=%q）", id, name, found[id])
		}
	}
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

func TestFindAllPrefectures_DBError(t *testing.T) {
	db, want := mustClosedDB(t)

	got, err := infrastructure.FindAllPrefectures(t.Context(), db)
	if got != nil || !errors.Is(err, want) || err == want {
		t.Errorf("FindAllPrefectures() = %v, %v, want nil, %%wで包んだ%v", got, err, want)
	}
}
