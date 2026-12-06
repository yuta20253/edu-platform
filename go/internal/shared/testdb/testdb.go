// Package testdb はテスト専用DBへの接続・テーブルの作成・テストごとのトランザクションを提供します。
// テストからのみimportし、本番コードからは使いません（コーディング規約「26. テスト」）。
package testdb

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open はテスト用DBに接続します。接続はテストの終了時に閉じます。
// GORMのコールバックは接続単位で共有されるため、コールバックを登録するテストも本関数で開き直します。
func Open(t testing.TB) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	if !strings.Contains(dsn, "test") {
		t.Fatalf("TEST_DATABASE_DSNがテスト用DBを指していません: %q", dsn)
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("テスト用DBへの接続に失敗しました: %v", err)
	}

	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	return db
}

// Begin はテスト専用のトランザクションを開始し、テストの終了時にロールバックします。
// MySQLのDDLは暗黙のコミットを起こすため、CreateTables はBeginより前に呼びます。
func Begin(t testing.TB, db *gorm.DB) *gorm.DB {
	t.Helper()

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("トランザクションの開始に失敗しました: %v", tx.Error)
	}

	t.Cleanup(func() { _ = tx.Rollback().Error })

	return tx
}

var uniqueSeq atomic.Int64

// Unique は一意制約のある列の値に付ける、数字だけの一意な接尾辞を返します。
// 並行に動く他のテスト・パッケージのトランザクションと値がぶつからないよう、時刻と連番から作ります。
func Unique(t testing.TB) string {
	t.Helper()

	return fmt.Sprintf("%d%04d", time.Now().UnixNano(), uniqueSeq.Add(1)%10000)
}
