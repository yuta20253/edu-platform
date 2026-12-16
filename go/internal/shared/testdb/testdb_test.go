package testdb_test

import (
	"fmt"
	"regexp"
	"runtime"
	"testing"
	"time"

	"gorm.io/gorm"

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
