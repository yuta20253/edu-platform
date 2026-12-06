package gormrepo_test

import (
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// openClosedDB は接続を閉じたDBを返します。すべてのクエリが失敗します。
// 他のテストのトランザクションとは別の接続のため、独立性は損なわれません。
func openClosedDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("sql.DBの取得に失敗しました: %v", err)
	}

	if err = sqlDB.Close(); err != nil {
		t.Fatalf("接続のクローズに失敗しました: %v", err)
	}

	return db
}
