package contextadapter_test

import (
	"context"
	"go/parser"
	"go/token"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/profile/application"
	"github.com/yuta20253/edu-platform/go/internal/profile/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func newDirectory(db *gorm.DB) application.AddressDirectory {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	return contextadapter.NewAddressDirectory(masterdata.NewContext(db, logger))
}

func mustBegin(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Addresses)

	return testdb.Begin(t, db)
}

func mustClosedDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("接続の取得に失敗しました: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}

	return db
}

func TestAddressDirectory_ExistsAddress(t *testing.T) {
	tx := mustBegin(t)
	prefID := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + testdb.Unique(t)})
	id := testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": prefID, "postal_code": "060-0001", "city": "市",
	})
	dir := newDirectory(tx)

	t.Run("実在する住所でtrue", func(t *testing.T) {
		got, err := dir.ExistsAddress(context.Background(), id)
		if err != nil || !got {
			t.Errorf("ExistsAddress() = (%v, %v), want (true, nil)", got, err)
		}
	})

	t.Run("実在しない住所でfalse", func(t *testing.T) {
		got, err := dir.ExistsAddress(context.Background(), id+100000)
		if err != nil || got {
			t.Errorf("ExistsAddress() = (%v, %v), want (false, nil)", got, err)
		}
	})

	t.Run("master-dataの失敗はエラーとして返る", func(t *testing.T) {
		got, err := newDirectory(mustClosedDB(t)).ExistsAddress(context.Background(), id)
		if err == nil || got {
			t.Errorf("ExistsAddress() = (%v, %v), want (false, エラー)", got, err)
		}
	})
}

func TestAddressDirectory_FindAddressByID_Found(t *testing.T) {
	tx := mustBegin(t)
	prefName := "県" + testdb.Unique(t)
	prefID := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": prefName})
	id := testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": prefID, "postal_code": "060-0001", "city": "札幌市", "town": "町域",
	})

	got, found, err := newDirectory(tx).FindAddressByID(context.Background(), id)
	if err != nil || !found {
		t.Fatalf("FindAddressByID() = (%+v, %v, %v), want found", got, found, err)
	}

	if got.ID != id || got.PostalCode != "060-0001" || got.City != "札幌市" ||
		got.Town == nil || *got.Town != "町域" ||
		got.PrefectureID == nil || *got.PrefectureID != prefID ||
		got.PrefectureName == nil || *got.PrefectureName != prefName {
		t.Errorf("FindAddressByID() = %+v", got)
	}
}

func TestAddressDirectory_FindAddressByID_NoPrefecture(t *testing.T) {
	tx := mustBegin(t)
	id := testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": nil, "postal_code": "060-0002", "city": "市", "town": nil,
	})

	got, found, err := newDirectory(tx).FindAddressByID(context.Background(), id)
	if err != nil || !found {
		t.Fatalf("FindAddressByID() = (%+v, %v, %v), want found", got, found, err)
	}

	if got.PrefectureID != nil || got.PrefectureName != nil || got.Town != nil {
		t.Errorf("FindAddressByID() = %+v, want PrefectureID・PrefectureName・Townがnil", got)
	}
}

func TestAddressDirectory_FindAddressByID_NotFound(t *testing.T) {
	tx := mustBegin(t)

	got, found, err := newDirectory(tx).FindAddressByID(context.Background(), 4000000000)
	if err != nil || found || got != (application.AddressView{}) {
		t.Errorf("FindAddressByID() = (%+v, %v, %v), want (AddressView{}, false, nil)", got, found, err)
	}

	t.Run("master-dataの失敗はエラーとして返る", func(t *testing.T) {
		_, found, err := newDirectory(mustClosedDB(t)).FindAddressByID(context.Background(), 1)
		if err == nil || found {
			t.Errorf("FindAddressByID() = (%v, %v), want (false, エラー)", found, err)
		}
	})
}

func TestAddressDirectory_DoesNotImportGorm(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("ディレクトリを読めません: %v", err)
	}

	checked := 0
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}

		file, err := parser.ParseFile(token.NewFileSet(), e.Name(), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("%sの解析に失敗しました: %v", e.Name(), err)
		}
		checked++

		for _, imp := range file.Imports {
			if strings.Contains(imp.Path.Value, "gorm.io") {
				t.Errorf("%s が %s をimportしています", e.Name(), imp.Path.Value)
			}
		}
	}

	if checked == 0 {
		t.Error("検査するソースファイルがありません")
	}
}
