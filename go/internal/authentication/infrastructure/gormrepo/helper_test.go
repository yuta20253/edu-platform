package gormrepo_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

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

// createRefs はロール4件と、高校・学年を作成します。高校・学年はテストの終了時に削除します。
func createRefs(t *testing.T, db *gorm.DB) testRefs {
	t.Helper()

	now := time.Now().UTC()
	refs := testRefs{roles: map[int32]uint{}}

	for _, name := range []int32{0, 1, 2, 3} {
		refs.roles[name] = mustInsert(t, db,
			"INSERT INTO user_roles (name, created_at, updated_at) VALUES (?, ?, ?)", name, now, now)
	}

	pref := mustInsert(t, db, "INSERT INTO prefectures (name, created_at, updated_at) "+
		"VALUES (?, ?, ?)", fmt.Sprintf("県%d", now.UnixNano()), now, now)
	refs.highSchool = mustInsert(t, db, "INSERT INTO high_schools "+
		"(name, prefecture_id, school_code, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		fmt.Sprintf("高校%d", now.UnixNano()%100000000), pref, "ABC", now, now)
	refs.grade = mustInsert(t, db,
		"INSERT INTO grades (high_school_id, year, created_at, updated_at) VALUES (?, ?, ?, ?)",
		refs.highSchool, 1, now, now)

	t.Cleanup(func() {
		_ = db.Exec("DELETE FROM users").Error
		_ = db.Exec("DELETE FROM grades WHERE id = ?", refs.grade).Error
		_ = db.Exec("DELETE FROM high_schools WHERE id = ?", refs.highSchool).Error
		_ = db.Exec("DELETE FROM prefectures WHERE id = ?", pref).Error
	})

	return refs
}

func mustInsert(t *testing.T, db *gorm.DB, query string, args ...any) uint {
	t.Helper()

	if err := db.Exec(query, args...).Error; err != nil {
		t.Fatalf("行の作成に失敗しました(%s): %v", query, err)
	}

	var id uint
	if err := db.Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; err != nil {
		t.Fatalf("作成した行のIDの取得に失敗しました: %v", err)
	}

	return id
}

func resetTables(t *testing.T, db *gorm.DB) {
	t.Helper()

	for _, table := range []string{"users", "user_roles"} {
		if err := db.Exec("DELETE FROM " + table).Error; err != nil {
			t.Fatalf("%s の初期化に失敗しました: %v", table, err)
		}
	}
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

func ptr[T any](v T) *T { return &v }

var userSeq atomic.Int64

// insertUser は users に行を作成します。未指定の必須項目は一意な既定値で補います。
func insertUser(t *testing.T, db *gorm.DB, refs testRefs, m gormrepo.UserModel) gormrepo.UserModel {
	t.Helper()

	n := userSeq.Add(1)
	if m.Email == "" {
		m.Email = fmt.Sprintf("user%d@example.com", n)
	}

	if m.JTI == "" {
		m.JTI = fmt.Sprintf("jti-%d-%d", n, time.Now().UnixNano())
	}

	if m.EncryptedPassword == "" {
		m.EncryptedPassword = "hash"
	}

	if m.UserRoleID == nil {
		m.UserRoleID = ptr(refs.roles[1])
	}

	if err := db.Create(&m).Error; err != nil {
		t.Fatalf("ユーザーの作成に失敗しました: %v", err)
	}

	return m
}

// reload は users の行を取り直します。
func reload(t *testing.T, db *gorm.DB, id uint) gormrepo.UserModel {
	t.Helper()

	var m gormrepo.UserModel
	if err := db.Take(&m, id).Error; err != nil {
		t.Fatalf("ユーザーの取得に失敗しました: %v", err)
	}

	return m
}
