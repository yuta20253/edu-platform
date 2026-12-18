package testdb_test

import (
	"fmt"
	"os"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

type columnInfo struct {
	ColumnName    string  `gorm:"column:COLUMN_NAME"`
	ColumnType    string  `gorm:"column:COLUMN_TYPE"`
	IsNullable    string  `gorm:"column:IS_NULLABLE"`
	ColumnDefault *string `gorm:"column:COLUMN_DEFAULT"`
}

func mustColumns(t *testing.T, db *gorm.DB, table string) map[string]columnInfo {
	t.Helper()

	var rows []columnInfo
	err := db.Raw(
		"SELECT COLUMN_NAME, COLUMN_TYPE, IS_NULLABLE, COLUMN_DEFAULT"+
			" FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?",
		table,
	).Scan(&rows).Error
	if err != nil {
		t.Fatalf("%sの列の取得に失敗しました: %v", table, err)
	}

	columns := make(map[string]columnInfo, len(rows))
	for _, r := range rows {
		columns[r.ColumnName] = r
	}

	return columns
}

// mustUniqueIndexColumns は、一意インデックスごとの列の並び（カンマ区切り）を返します。
func mustUniqueIndexColumns(t *testing.T, db *gorm.DB, table string) map[string]bool {
	t.Helper()

	var rows []struct {
		Columns string `gorm:"column:cols"`
	}
	err := db.Raw(
		"SELECT GROUP_CONCAT(COLUMN_NAME ORDER BY SEQ_IN_INDEX) AS cols"+
			" FROM information_schema.STATISTICS"+
			" WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND NON_UNIQUE = 0"+
			" GROUP BY INDEX_NAME",
		table,
	).Scan(&rows).Error
	if err != nil {
		t.Fatalf("%sの一意インデックスの取得に失敗しました: %v", table, err)
	}

	got := make(map[string]bool, len(rows))
	for _, r := range rows {
		got[r.Columns] = true
	}

	return got
}

func mustTableExists(t *testing.T, db *gorm.DB, table string) bool {
	t.Helper()

	var n int64
	err := db.Raw(
		"SELECT COUNT(*) FROM information_schema.TABLES"+
			" WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?",
		table,
	).Scan(&n).Error
	if err != nil {
		t.Fatalf("%sの存在確認に失敗しました: %v", table, err)
	}

	return n == 1
}

func TestCreateTables_Idempotent(t *testing.T) {
	db := testdb.Open(t)
	all := []testdb.Table{testdb.Prefectures, testdb.Addresses, testdb.HighSchools, testdb.Grades}

	// 2回目も CREATE TABLE IF NOT EXISTS のためエラーにならない（失敗時は CreateTables が t.Fatalf する）
	testdb.CreateTables(t, db, all...)
	testdb.CreateTables(t, db, all...)

	for _, table := range all {
		if !mustTableExists(t, db, string(table)) {
			t.Errorf("CreateTables後に%sが存在しません", table)
		}
	}
}

func TestCreateTables_HighSchoolsDefinition(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.HighSchools)

	columns := mustColumns(t, db, "high_schools")

	csvManaged, ok := columns["csv_managed"]
	if !ok {
		t.Fatal("high_schoolsにcsv_managedの列がありません")
	}
	if csvManaged.ColumnType != "tinyint(1)" || csvManaged.IsNullable != "NO" ||
		csvManaged.ColumnDefault == nil || *csvManaged.ColumnDefault != "0" {
		t.Errorf("csv_managed = %+v, want tinyint(1) NOT NULL DEFAULT 0", csvManaged)
	}

	schoolCode, ok := columns["school_code"]
	if !ok {
		t.Fatal("high_schoolsにschool_codeの列がありません")
	}
	if schoolCode.ColumnType != "varchar(255)" || schoolCode.IsNullable != "YES" {
		t.Errorf("school_code = %+v, want varchar(255) NULL", schoolCode)
	}

	uniques := mustUniqueIndexColumns(t, db, "high_schools")
	for _, want := range []string{"school_code", "name,prefecture_id"} {
		if !uniques[want] {
			t.Errorf("high_schoolsの一意インデックス = %v, want %qを含む", uniques, want)
		}
	}
}

func TestCreateTables_CreatesReferencedTables(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Grades)

	for _, table := range []string{"prefectures", "high_schools", "grades"} {
		if !mustTableExists(t, db, table) {
			t.Errorf("Gradesの指定で参照先の%sが作られていません", table)
		}
	}
}

func TestBegin_RollsBackAfterTest(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Prefectures)

	var id uint
	t.Run("トランザクション内で挿入する", func(t *testing.T) {
		tx := testdb.Begin(t, db)
		id = testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + testdb.Unique(t)})

		var n int64
		if err := tx.Table("prefectures").Where("id = ?", id).Count(&n).Error; err != nil {
			t.Fatalf("挿入した行の確認に失敗しました: %v", err)
		}
		if n != 1 {
			t.Fatalf("トランザクション内で挿入した行の件数 = %d, want 1", n)
		}
	})

	var n int64
	if err := db.Table("prefectures").Where("id = ?", id).Count(&n).Error; err != nil {
		t.Fatalf("ロールバック後の確認に失敗しました: %v", err)
	}
	if n != 0 {
		t.Errorf("サブテスト終了後の行の件数 = %d, want 0（ロールバックされていない）", n)
	}
}

func TestInsert_ReturnsIDAndFillsTimestamps(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Prefectures)
	tx := testdb.Begin(t, db)

	name := "県" + testdb.Unique(t)
	id := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": name})
	if id == 0 {
		t.Fatal("Insert() = 0, want 採番されたid")
	}

	var row struct {
		Name      string
		CreatedAt time.Time
		UpdatedAt time.Time
	}
	err := tx.Raw("SELECT name, created_at, updated_at FROM prefectures WHERE id = ?", id).
		Scan(&row).Error
	if err != nil {
		t.Fatalf("挿入した行の取得に失敗しました: %v", err)
	}
	if row.Name != name {
		t.Errorf("name = %q, want %q", row.Name, name)
	}
	if row.CreatedAt.IsZero() || row.UpdatedAt.IsZero() {
		t.Errorf("created_at = %v, updated_at = %v, want 現在時刻", row.CreatedAt, row.UpdatedAt)
	}
}

func TestUnique(t *testing.T) {
	hex8 := regexp.MustCompile(`^[0-9a-f]{8}$`)
	seen := make(map[string]bool)

	for range 100 {
		got := testdb.Unique(t)
		if !hex8.MatchString(got) {
			t.Fatalf("Unique() = %q, want 8文字の16進文字列", got)
		}
		if seen[got] {
			t.Fatalf("Unique() = %q が重複しました", got)
		}
		seen[got] = true
	}
}

// fatalRecorder は、Fatalf の呼び出しを記録して、呼び出し元の goroutine を打ち切る testing.TB です。
type fatalRecorder struct {
	testing.TB
	message string
	called  bool
}

func (r *fatalRecorder) Helper() {}

func (r *fatalRecorder) Fatalf(format string, args ...any) {
	r.called = true
	r.message = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func TestOpen_RejectsDSNNotPointingAtTestDatabase(t *testing.T) {
	tests := []struct {
		name string
		dsn  string
	}{
		{name: "DB名にtestを含まない", dsn: "root:x@tcp(127.0.0.1:1)/dev"},
		{name: "ホスト名だけがtestを含む", dsn: "root:x@tcp(test-bastion:1)/myapp_production"},
		{name: "ユーザー名だけがtestを含む", dsn: "test:x@tcp(127.0.0.1:1)/myapp_production"},
		{name: "パスワードだけがtestを含む", dsn: "root:test@tcp(127.0.0.1:1)/myapp_production"},
		{name: "パラメータだけがtestを含む", dsn: "root:x@tcp(127.0.0.1:1)/myapp_production?app=test"},
		{name: "DB名の途中にtestを含む", dsn: "root:x@tcp(127.0.0.1:1)/test_data"},
		{name: "DB名が空", dsn: "root:x@tcp(127.0.0.1:1)/"},
		{name: "DSNが解釈できない", dsn: "これはDSNではない_test"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 接続先は存在しない。保護が効かず接続を試みれば、Fatalfの文言が接続失敗のものになる。
			t.Setenv("TEST_DATABASE_DSN", tt.dsn)

			rec := &fatalRecorder{}
			done := make(chan struct{})
			go func() {
				defer close(done)
				testdb.Open(rec)
			}()
			<-done

			if !rec.called {
				t.Fatal("テスト用DBでないDSNでFatalfが呼ばれませんでした")
			}
			if regexp.MustCompile("接続に失敗").MatchString(rec.message) {
				t.Errorf("接続を試みた後にFatalfしています: %q", rec.message)
			}
		})
	}
}

func TestRequireDSN(t *testing.T) {
	tests := []struct {
		name    string
		dsn     string
		wantErr bool
	}{
		{name: "DB名が_testで終わる", dsn: "root:x@tcp(127.0.0.1:1)/myapp_test?charset=utf8mb4"},
		{name: "パスワードだけがtestを含む開発用DB", dsn: "user:testpw@tcp(localhost:3306)/edu_dev", wantErr: true},
		{name: "ホスト名だけがtestを含む", dsn: "root:x@tcp(test-bastion:1)/myapp_production", wantErr: true},
		{name: "DB名の途中にtestを含む", dsn: "root:x@tcp(127.0.0.1:1)/test_data", wantErr: true},
		{name: "未設定", dsn: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TEST_DATABASE_DSN", tt.dsn)

			rec := &fatalRecorder{}
			var got string
			done := make(chan struct{})
			go func() {
				defer close(done)
				got = testdb.RequireDSN(rec)
			}()
			<-done

			if rec.called != tt.wantErr {
				t.Fatalf("Fatalfの呼び出し = %v, want %v（%q）", rec.called, tt.wantErr, rec.message)
			}
			if !tt.wantErr && got != tt.dsn {
				t.Errorf("RequireDSN() = %q, want %q", got, tt.dsn)
			}
		})
	}
}

func TestInsert_RejectsConnectionPool(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Prefectures)

	// トランザクションでない接続プールでは、INSERT と LAST_INSERT_ID() が別の接続で走るおそれがある
	name := "県" + testdb.Unique(t)
	rec := &fatalRecorder{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		testdb.Insert(rec, db, testdb.Prefectures, map[string]any{"name": name})
	}()
	<-done

	if !rec.called {
		t.Fatal("接続プールを渡してもFatalfが呼ばれませんでした")
	}

	var n int64
	err := db.Raw("SELECT COUNT(*) FROM prefectures WHERE name = ?", name).Scan(&n).Error
	if err != nil {
		t.Fatalf("行の確認に失敗しました: %v", err)
	}
	if n != 0 {
		t.Errorf("接続プールを拒否したのに%d行挿入されました", n)
	}
}

// openScratchDB は、このテスト専用の空のDB（名前は _test で終わる）を作って接続し、テストの終了時に削除します。
func openScratchDB(t *testing.T) *gorm.DB {
	t.Helper()

	admin := testdb.Open(t)
	cfg, err := driver.ParseDSN(os.Getenv("TEST_DATABASE_DSN"))
	if err != nil {
		t.Fatalf("TEST_DATABASE_DSNを解釈できません: %v", err)
	}

	name := "edu_scratch_" + testdb.Unique(t) + "_test"
	if createErr := admin.Exec("CREATE DATABASE `" + name + "`").Error; createErr != nil {
		t.Fatalf("作業用DBの作成に失敗しました: %v", createErr)
	}
	t.Cleanup(func() {
		if dropErr := admin.Exec("DROP DATABASE `" + name + "`").Error; dropErr != nil {
			t.Errorf("作業用DBの削除に失敗しました: %v", dropErr)
		}
	})

	cfg.DBName = name
	db, err := gorm.Open(mysql.Open(cfg.FormatDSN()), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("作業用DBへの接続に失敗しました: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	return db
}

func TestCreateTables_RejectsLeftoverTableWithMissingColumns(t *testing.T) {
	db := openScratchDB(t)

	// 以前のテスト用ヘルパーが作っていた簡易版（csv_managed などの列が無い）
	if err := db.Exec("CREATE TABLE `high_schools` (`id` bigint NOT NULL AUTO_INCREMENT, " +
		"`name` varchar(50) NOT NULL, PRIMARY KEY (`id`))").Error; err != nil {
		t.Fatalf("簡易版のhigh_schoolsの作成に失敗しました: %v", err)
	}

	rec := &fatalRecorder{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		testdb.CreateTables(rec, db, testdb.HighSchools)
	}()
	<-done

	if !rec.called {
		t.Fatal("列が足りない既存のテーブルがあってもFatalfが呼ばれませんでした")
	}
	for _, want := range []string{"high_schools", "csv_managed", "作り直"} {
		if !strings.Contains(rec.message, want) {
			t.Errorf("Fatalfの文言 = %q, want %qを含む", rec.message, want)
		}
	}
}

func TestCreateTables_AcceptsExistingTableWithAllColumns(t *testing.T) {
	db := openScratchDB(t)

	testdb.CreateTables(t, db, testdb.Grades)
	// 列が揃っていれば、2回目以降は何も起こらない
	testdb.CreateTables(t, db, testdb.Grades, testdb.Addresses)
}
