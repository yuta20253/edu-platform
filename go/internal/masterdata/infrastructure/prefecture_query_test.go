package infrastructure_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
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

func TestFindAllPrefectures_OrderByID(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Prefectures)
	tx := testdb.Begin(t, db)

	// name には一意の索引があるため、id の順と name の順が逆になる行を作る
	suffix := testdb.Unique(t)
	var want []uint
	for _, prefix := range []string{"c", "b", "a"} {
		want = append(want,
			testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": prefix + suffix}))
	}

	rows, err := infrastructure.FindAllPrefectures(t.Context(), tx)
	if err != nil {
		t.Fatalf("FindAllPrefectures() error = %v, want nil", err)
	}

	var got []uint
	for _, p := range rows {
		if slices.Contains(want, p.ID) {
			got = append(got, p.ID)
		}
	}

	if !slices.Equal(got, want) {
		t.Errorf("FindAllPrefectures()のidの順 = %v, want %v", got, want)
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

// mustFailWithWrappedError は、閉じた接続を call に渡し、結果が nil で、
// 元のエラーを %w で包んだエラー（元のエラーそのものではない）が返ることを確かめるサブテストを実行します。
func mustFailWithWrappedError[T any](
	t *testing.T,
	name string,
	call func(ctx context.Context, db *gorm.DB) (T, error),
) {
	t.Helper()

	t.Run(name, func(t *testing.T) {
		db, want := mustClosedDB(t)

		got, err := call(t.Context(), db)
		if !reflect.ValueOf(got).IsNil() || !errors.Is(err, want) || err == want {
			t.Errorf("%s() = %v, %v, want nil, %%wで包んだ%v", name, got, err, want)
		}
	})
}

func TestFindAllPrefectures_InCallerTransaction(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Prefectures)
	errRollback := errors.New("rollback") // fn から返してロールバックさせる

	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, tx *gorm.DB) error {
		name := "県" + testdb.Unique(t)
		id := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": name})

		// 通常の接続 db を渡しても、ctx のトランザクションを使うため未コミットの行が見える
		got, err := infrastructure.FindAllPrefectures(ctx, db)
		if err != nil {
			t.Fatalf("FindAllPrefectures() error = %v, want nil", err)
		}
		if !slices.ContainsFunc(got, func(p infrastructure.PrefectureRow) bool {
			return p.ID == id && p.Name == name
		}) {
			t.Errorf("FindAllPrefectures()にトランザクション内で作成した未コミットの行(id=%d)が含まれません", id)
		}

		return errRollback
	})
	if !errors.Is(err, errRollback) {
		t.Fatalf("RunInTx() error = %v, want %v", err, errRollback)
	}
}
