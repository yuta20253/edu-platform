package gormrepo_test

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
)

// testLockName は users を使うテストを、パッケージをまたいで逐次実行するための名前付きロックです。
// go test ./... はパッケージを並行に実行するため、user Context・jobqueue のテストと同じ名前を使います。
const testLockName = "edu_platform_jobs_users_test"

// refDDL は、既存のスキーマが無い（CIの空のDB）場合に外部キーの参照先として使う最小限のテーブルです。
var refDDL = []string{
	"CREATE TABLE IF NOT EXISTS prefectures (id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, " +
		"name varchar(255) NOT NULL, created_at datetime(6) NOT NULL, updated_at datetime(6) NOT NULL)",
	"CREATE TABLE IF NOT EXISTS high_schools (id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, " +
		"name varchar(50) NOT NULL, prefecture_id bigint NOT NULL, school_code varchar(255), " +
		"created_at datetime(6) NOT NULL, updated_at datetime(6) NOT NULL)",
	"CREATE TABLE IF NOT EXISTS grades (id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, " +
		"high_school_id bigint NOT NULL, year int NOT NULL, " +
		"created_at datetime(6) NOT NULL, updated_at datetime(6) NOT NULL)",
}

// testRefs はテストで作成した参照先の行のIDです。roles は user_roles.name の整数がキーです。
type testRefs struct {
	roles      map[int32]uint
	highSchool uint
	grade      uint
}

// setupTestDB はテスト用DBに接続して名前付きロックを取得し、users・user_roles を空にしたうえで、
// ロール4件と高校・学年を作成します。外部キーの参照先がある環境（既存スキーマ）でも動きます。
func setupTestDB(t *testing.T) (*gorm.DB, testRefs) {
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

	// 接続はテストの終了時（ロックの解放など他の後始末の後）に閉じる
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	lockTestDB(t, db)

	if err := db.AutoMigrate(&gormrepo.UserRoleModel{}, &gormrepo.UserModel{}); err != nil {
		t.Fatalf("AutoMigrateに失敗しました: %v", err)
	}

	for _, ddl := range refDDL {
		if err := db.Exec(ddl).Error; err != nil {
			t.Fatalf("参照先テーブルの作成に失敗しました: %v", err)
		}
	}

	resetTables(t, db)
	t.Cleanup(func() { resetTables(t, db) })

	return db, createRefs(t, db)
}

// lockTestDB は名前付きロックを取得し、テストの終了時に解放します。
// ロックはDB接続単位のため、取得した接続を解放まで保持します。
func lockTestDB(t *testing.T, db *gorm.DB) {
	t.Helper()

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("DB接続の取得に失敗しました: %v", err)
	}

	conn, err := sqlDB.Conn(context.Background())
	if err != nil {
		t.Fatalf("DB接続の取得に失敗しました: %v", err)
	}

	var got sql.NullInt64
	if err := conn.QueryRowContext(context.Background(), "SELECT GET_LOCK(?, 120)",
		testLockName).Scan(&got); err != nil || got.Int64 != 1 {
		t.Fatalf("テスト用ロックの取得に失敗しました: %v (%v)", err, got)
	}

	t.Cleanup(func() {
		_, _ = conn.ExecContext(context.Background(), "SELECT RELEASE_LOCK(?)", testLockName)
		_ = conn.Close()
	})
}
