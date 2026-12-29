package testdb_test

import (
	"fmt"
	"maps"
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

type foreignKeyInfo struct {
	Column     string `gorm:"column:COLUMN_NAME"`
	RefTable   string `gorm:"column:REFERENCED_TABLE_NAME"`
	Constraint string `gorm:"column:CONSTRAINT_NAME"`
}

// mustForeignKeys は、外部キー名ごとの（列, 参照先テーブル）を返します。
func mustForeignKeys(t *testing.T, db *gorm.DB, table string) map[string][2]string {
	t.Helper()

	var rows []foreignKeyInfo
	err := db.Raw(
		"SELECT COLUMN_NAME, REFERENCED_TABLE_NAME, CONSTRAINT_NAME"+
			" FROM information_schema.KEY_COLUMN_USAGE"+
			" WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND REFERENCED_TABLE_NAME IS NOT NULL",
		table,
	).Scan(&rows).Error
	if err != nil {
		t.Fatalf("%sの外部キーの取得に失敗しました: %v", table, err)
	}

	got := make(map[string][2]string, len(rows))
	for _, r := range rows {
		got[r.Constraint] = [2]string{r.Column, r.RefTable}
	}

	return got
}

func TestCreateTables_UsersTables(t *testing.T) {
	t.Run("新しいテーブルが作られる", testUsersTablesAreCreated)
	t.Run("参照先が先に作られる", testUsersReferencedTablesAreCreatedFirst)
	t.Run("usersがschema.rbと同じ列・NULL可否・既定値・一意制約・外部キーを持つ", testUsersMatchesSchema)
}

// 新しいテーブルが作られる
func testUsersTablesAreCreated(t *testing.T) {
	db := openScratchDB(t)
	testdb.CreateTables(t, db, testdb.SchoolClasses, testdb.UserRoles, testdb.Users)

	for _, table := range []string{"school_classes", "user_roles", "users"} {
		if !mustTableExists(t, db, table) {
			t.Errorf("CreateTables後に%sが存在しません", table)
		}
	}
}

// 参照先が先に作られる
func testUsersReferencedTablesAreCreatedFirst(t *testing.T) {
	db := openScratchDB(t)
	// 参照先は呼び出しで指定しない。先に作られていなければ外部キーの定義でDDLが失敗する
	testdb.CreateTables(t, db, testdb.Users)

	for _, table := range []string{
		"grades", "high_schools", "addresses", "prefectures", "user_roles", "school_classes", "users",
	} {
		if !mustTableExists(t, db, table) {
			t.Errorf("Usersの指定で参照先の%sが作られていません", table)
		}
	}
}

// usersColumn は、users テーブルの1列の期待する定義です。
type usersColumn struct {
	column string
	typ    string
	null   bool
	deflt  *string
}

// usersColumns は、Railsの db/schema.rb の users の列です。
var usersColumns = []usersColumn{
	{column: "id", typ: "bigint"},
	{column: "email", typ: "varchar(255)"},
	{column: "encrypted_password", typ: "varchar(255)"},
	{column: "reset_password_token", typ: "varchar(255)", null: true},
	{column: "reset_password_sent_at", typ: "datetime(6)", null: true},
	{column: "remember_created_at", typ: "datetime(6)", null: true},
	{column: "name", typ: "varchar(100)", null: true},
	{column: "name_kana", typ: "varchar(100)", null: true},
	{column: "user_role_id", typ: "bigint", null: true},
	{column: "jti", typ: "varchar(255)"},
	{column: "deleted_at", typ: "datetime(6)", null: true},
	{column: "created_at", typ: "datetime(6)"},
	{column: "updated_at", typ: "datetime(6)"},
	{column: "high_school_id", typ: "bigint", null: true},
	{column: "address_id", typ: "bigint", null: true},
	{column: "grade_id", typ: "bigint", null: true},
	{column: "password_reset_required", typ: "tinyint(1)", deflt: ptr("0")},
	{column: "activated_at", typ: "datetime(6)", null: true},
	{column: "school_class_id", typ: "bigint", null: true},
	{column: "student_number", typ: "varchar(255)", null: true},
}

// usersがschema.rbと同じ列・NULL可否・既定値・一意制約・外部キーを持つ
func testUsersMatchesSchema(t *testing.T) {
	db := openScratchDB(t)
	testdb.CreateTables(t, db, testdb.Users)

	requireUsersColumns(t, db)
	requireUsersKeys(t, db)
	requireUserRolesAndSchoolClasses(t, db)
}

func requireUsersColumns(t *testing.T, db *gorm.DB) {
	t.Helper()

	columns := mustColumns(t, db, "users")
	if len(columns) != len(usersColumns) {
		t.Errorf("usersの列数 = %d, want %d", len(columns), len(usersColumns))
	}
	for _, want := range usersColumns {
		got, ok := columns[want.column]
		if !ok {
			t.Errorf("usersに列%sがありません", want.column)

			continue
		}
		wantNull := "NO"
		if want.null {
			wantNull = "YES"
		}
		if got.ColumnType != want.typ || got.IsNullable != wantNull {
			t.Errorf("users.%s = %s・NULL可%s, want %s・NULL可%s",
				want.column, got.ColumnType, got.IsNullable, want.typ, wantNull)
		}
		if (got.ColumnDefault == nil) != (want.deflt == nil) ||
			(want.deflt != nil && *got.ColumnDefault != *want.deflt) {
			t.Errorf("users.%s の既定値 = %v, want %v", want.column, got.ColumnDefault, want.deflt)
		}
	}
}

func requireUsersKeys(t *testing.T, db *gorm.DB) {
	t.Helper()

	uniques := mustUniqueIndexColumns(t, db, "users")
	for _, want := range []string{"email", "jti", "reset_password_token", "student_number"} {
		if !uniques[want] {
			t.Errorf("usersの一意インデックス = %v, want %qを含む", uniques, want)
		}
	}

	wantFKs := map[string][2]string{
		"fk_rails_eb2fc738e4": {"address_id", "addresses"},
		"fk_rails_6bdbc6c887": {"grade_id", "grades"},
		"fk_rails_b118942d0f": {"high_school_id", "high_schools"},
		"fk_rails_cd47c15ffb": {"school_class_id", "school_classes"},
		"fk_rails_fa83e8f093": {"user_role_id", "user_roles"},
	}
	gotFKs := mustForeignKeys(t, db, "users")
	if len(gotFKs) != len(wantFKs) {
		t.Errorf("usersの外部キー = %v, want %v", gotFKs, wantFKs)
	}
	for name, want := range wantFKs {
		if gotFKs[name] != want {
			t.Errorf("usersの外部キー%s = %v, want %v", name, gotFKs[name], want)
		}
	}
}

// requireUserRolesAndSchoolClasses は、users の参照先として付随して作られる2つのテーブルも、
// schema.rbと同じ定義であることを確かめます。
func requireUserRolesAndSchoolClasses(t *testing.T, db *gorm.DB) {
	t.Helper()

	roleColumns := mustColumns(t, db, "user_roles")
	if name := roleColumns["name"]; name.ColumnType != "int" || name.IsNullable != "NO" ||
		name.ColumnDefault == nil || *name.ColumnDefault != "1" {
		t.Errorf("user_roles.name = %+v, want int NOT NULL DEFAULT 1", name)
	}
	if !mustUniqueIndexColumns(t, db, "user_roles")["name"] {
		t.Error("user_rolesにnameの一意インデックスがありません")
	}

	wantClassFK := [2]string{"grade_id", "grades"}
	if got := mustForeignKeys(t, db, "school_classes")["fk_rails_dd2c130d97"]; got != wantClassFK {
		t.Errorf("school_classesの外部キーfk_rails_dd2c130d97 = %v, want %v", got, wantClassFK)
	}
}

func ptr(s string) *string { return &s }

func TestCreateTables_UserPersonalInfosDefinition(t *testing.T) {
	db := openScratchDB(t)
	// 参照先のusersは呼び出しで指定しない。先に作られていなければ外部キーの定義でDDLが失敗する
	testdb.CreateTables(t, db, testdb.UserPersonalInfos)

	if !mustTableExists(t, db, "users") {
		t.Error("UserPersonalInfosの指定で参照先のusersが作られていません")
	}

	columns := mustColumns(t, db, "user_personal_infos")
	want := []usersColumn{
		{column: "id", typ: "bigint"},
		{column: "user_id", typ: "bigint"},
		{column: "phone_number", typ: "varchar(255)", null: true},
		{column: "birthday", typ: "date", null: true},
		{column: "gender", typ: "int", null: true},
		{column: "deleted_at", typ: "datetime(6)", null: true},
		{column: "created_at", typ: "datetime(6)"},
		{column: "updated_at", typ: "datetime(6)"},
	}
	if len(columns) != len(want) {
		t.Errorf("user_personal_infosの列数 = %d, want %d", len(columns), len(want))
	}
	for _, w := range want {
		got, ok := columns[w.column]
		if !ok {
			t.Errorf("user_personal_infosに列%sがありません", w.column)

			continue
		}
		wantNull := "NO"
		if w.null {
			wantNull = "YES"
		}
		if got.ColumnType != w.typ || got.IsNullable != wantNull || got.ColumnDefault != nil {
			t.Errorf("user_personal_infos.%s = %s・NULL可%s・既定値%v, want %s・NULL可%s・既定値なし",
				w.column, got.ColumnType, got.IsNullable, got.ColumnDefault, w.typ, wantNull)
		}
	}

	// user_idには索引のみで、一意制約は無い
	if uniques := mustUniqueIndexColumns(t, db, "user_personal_infos"); uniques["user_id"] {
		t.Errorf("user_personal_infosの一意インデックス = %v, want user_idを含まない", uniques)
	}

	wantFK := [2]string{"user_id", "users"}
	if got := mustForeignKeys(t, db, "user_personal_infos")["fk_rails_b351ba5654"]; got != wantFK {
		t.Errorf("user_personal_infosの外部キーfk_rails_b351ba5654 = %v, want %v", got, wantFK)
	}
}

func TestCreateCurriculumTables(t *testing.T) {
	db := openScratchDB(t)
	// 参照先は呼び出しで指定しない。先に作られていなければ外部キーの定義でDDLが失敗する
	testdb.CreateTables(t, db, testdb.Courses, testdb.Subjects, testdb.QuestionChoices,
		testdb.QuestionHints, testdb.QuestionExplanations)

	for _, tt := range curriculumTables() {
		t.Run(tt.table, func(t *testing.T) {
			requireColumnDefinitions(t, db, tt.table, tt.columns)

			uniques := mustUniqueIndexColumns(t, db, tt.table)
			for _, want := range tt.uniques {
				if !uniques[want] {
					t.Errorf("%sの一意インデックス = %v, want %qを含む", tt.table, uniques, want)
				}
			}

			if got := mustForeignKeys(t, db, tt.table); !maps.Equal(got, tt.fks) {
				t.Errorf("%sの外部キー = %v, want %v", tt.table, got, tt.fks)
			}
		})
	}
}

// curriculumTable は、学習内容の1テーブルの期待する定義です。
type curriculumTable struct {
	table   string
	columns []usersColumn // id・created_at・updated_at を除く
	uniques []string
	fks     map[string][2]string
}

// curriculumTables は、Railsの db/schema.rb の学習内容のテーブルの定義です。
func curriculumTables() []curriculumTable {
	common := []usersColumn{
		{column: "id", typ: "bigint"},
		{column: "created_at", typ: "datetime(6)"},
		{column: "updated_at", typ: "datetime(6)"},
	}
	deletedAt := usersColumn{column: "deleted_at", typ: "datetime(6)", null: true}
	child := []usersColumn{deletedAt, {column: "question_id", typ: "bigint"}}

	tables := []curriculumTable{
		{table: "subjects", columns: []usersColumn{{column: "name", typ: "varchar(255)"}}},
		{table: "courses", columns: []usersColumn{
			deletedAt,
			{column: "subject_id", typ: "bigint", null: true},
			{column: "level_number", typ: "int", deflt: ptr("1")},
			{column: "level_name", typ: "varchar(255)"},
			{column: "description", typ: "text", null: true},
		}},
		{table: "units", columns: []usersColumn{
			deletedAt,
			{column: "course_id", typ: "bigint"},
			{column: "unit_name", typ: "varchar(255)"},
		}, fks: map[string][2]string{"fk_rails_6c4c220fd7": {"course_id", "courses"}}},
		{table: "questions", columns: []usersColumn{
			deletedAt,
			{column: "unit_id", typ: "bigint"},
			{column: "question_text", typ: "text"},
			{column: "correct_answer", typ: "text"},
		}, fks: map[string][2]string{"fk_rails_d0f0d006bb": {"unit_id", "units"}}},
		{table: "question_choices", columns: append([]usersColumn{
			{column: "choice_number", typ: "int", null: true},
			{column: "choice_text", typ: "text", null: true},
		}, child...), uniques: []string{"question_id,choice_number"},
			fks: map[string][2]string{"fk_rails_e0c1562c5c": {"question_id", "questions"}}},
		{table: "question_hints", columns: append([]usersColumn{
			{column: "step_number", typ: "int", null: true},
			{column: "hint_text", typ: "text", null: true},
		}, child...), uniques: []string{"question_id,step_number"},
			fks: map[string][2]string{"fk_rails_3a1bbd2110": {"question_id", "questions"}}},
		{table: "question_explanations", columns: append([]usersColumn{
			{column: "explanation_type", typ: "varchar(255)", null: true},
			{column: "explanation_text", typ: "text", null: true},
		}, child...), uniques: []string{"question_id,explanation_type"},
			fks: map[string][2]string{"fk_rails_421a5de3c7": {"question_id", "questions"}}},
	}
	for i := range tables {
		tables[i].columns = append(tables[i].columns, common...)
	}

	return tables
}

// requireColumnDefinitions は、table の列・型・NULL可否・既定値が want と一致することを確かめます。
func requireColumnDefinitions(t *testing.T, db *gorm.DB, table string, want []usersColumn) {
	t.Helper()

	columns := mustColumns(t, db, table)
	if len(columns) != len(want) {
		t.Errorf("%sの列数 = %d, want %d", table, len(columns), len(want))
	}
	for _, w := range want {
		got, ok := columns[w.column]
		if !ok {
			t.Errorf("%sに列%sがありません", table, w.column)

			continue
		}
		wantNull := "NO"
		if w.null {
			wantNull = "YES"
		}
		if got.ColumnType != w.typ || got.IsNullable != wantNull {
			t.Errorf("%s.%s = %s・NULL可%s, want %s・NULL可%s",
				table, w.column, got.ColumnType, got.IsNullable, w.typ, wantNull)
		}
		if (got.ColumnDefault == nil) != (w.deflt == nil) ||
			(w.deflt != nil && *got.ColumnDefault != *w.deflt) {
			t.Errorf("%s.%s の既定値 = %v, want %v", table, w.column, got.ColumnDefault, w.deflt)
		}
	}
}

func TestCreateTables_GoalTables(t *testing.T) {
	db := openScratchDB(t)
	// 参照先は呼び出しで指定しない。先に作られていなければ外部キーの定義でDDLが失敗する
	testdb.CreateTables(t, db, testdb.TaskUnits)

	for _, tt := range goalTables() {
		t.Run(tt.table, func(t *testing.T) {
			requireColumnDefinitions(t, db, tt.table, tt.columns)

			uniques := mustUniqueIndexColumns(t, db, tt.table)
			for _, want := range tt.uniques {
				if !uniques[want] {
					t.Errorf("%sの一意インデックス = %v, want %qを含む", tt.table, uniques, want)
				}
			}

			if got := mustForeignKeys(t, db, tt.table); !maps.Equal(got, tt.fks) {
				t.Errorf("%sの外部キー = %v, want %v", tt.table, got, tt.fks)
			}
		})
	}
}

func TestCreateTables(t *testing.T) {
	db := openScratchDB(t)
	// 参照先は呼び出しで指定しない。先に作られていなければ外部キーの定義でDDLが失敗する
	testdb.CreateTables(t, db, testdb.QuestionHistories)

	tt := questionHistoriesTable()
	requireColumnDefinitions(t, db, tt.table, tt.columns)

	uniques := mustUniqueIndexColumns(t, db, tt.table)
	for _, want := range tt.uniques {
		if !uniques[want] {
			t.Errorf("%sの一意インデックス = %v, want %qを含む", tt.table, uniques, want)
		}
	}

	if got := mustForeignKeys(t, db, tt.table); !maps.Equal(got, tt.fks) {
		t.Errorf("%sの外部キー = %v, want %v", tt.table, got, tt.fks)
	}
}

// questionHistoriesTable は、Railsの db/schema.rb の解答履歴のテーブルの定義です。
func questionHistoriesTable() curriculumTable {
	return curriculumTable{
		table: "question_histories",
		columns: []usersColumn{
			{column: "id", typ: "bigint"},
			{column: "user_id", typ: "bigint"},
			{column: "course_id", typ: "bigint"},
			{column: "unit_id", typ: "bigint"},
			{column: "question_id", typ: "bigint"},
			{column: "question_choice_id", typ: "bigint"},
			{column: "answer_text", typ: "text", null: true},
			{column: "time_spent_sec", typ: "int", null: true},
			{column: "is_correct", typ: "tinyint(1)", deflt: ptr("0")},
			{column: "explanation_viewed", typ: "tinyint(1)", deflt: ptr("0")},
			{column: "answered_at", typ: "datetime(6)"},
			{column: "deleted_at", typ: "datetime(6)", null: true},
			{column: "created_at", typ: "datetime(6)"},
			{column: "updated_at", typ: "datetime(6)"},
			{column: "task_id", typ: "bigint"},
		},
		uniques: []string{"user_id,task_id,unit_id,question_id"},
		fks: map[string][2]string{
			"fk_rails_da0bd8e8ed": {"course_id", "courses"},
			"fk_rails_c06b31aa3a": {"question_choice_id", "question_choices"},
			"fk_rails_09c4b9fbbf": {"question_id", "questions"},
			"fk_rails_cd6d272f4b": {"task_id", "tasks"},
			"fk_rails_8cb2d37417": {"unit_id", "units"},
			"fk_rails_6d57d3a89e": {"user_id", "users"},
		},
	}
}

// goalTables は、Railsの db/schema.rb の目標・タスクのテーブルの定義です。
func goalTables() []curriculumTable {
	common := []usersColumn{
		{column: "id", typ: "bigint"},
		{column: "created_at", typ: "datetime(6)"},
		{column: "updated_at", typ: "datetime(6)"},
	}
	deletedAt := usersColumn{column: "deleted_at", typ: "datetime(6)", null: true}

	tables := []curriculumTable{
		{table: "goals", columns: []usersColumn{
			deletedAt,
			{column: "user_id", typ: "bigint"},
			{column: "title", typ: "varchar(255)"},
			{column: "description", typ: "text", null: true},
			{column: "due_date", typ: "date", null: true},
			{column: "status", typ: "int", deflt: ptr("0")},
		}, fks: map[string][2]string{"fk_rails_c5fd9c8a38": {"user_id", "users"}}},
		{table: "tasks", columns: []usersColumn{
			deletedAt,
			{column: "user_id", typ: "bigint"},
			{column: "goal_id", typ: "bigint", null: true},
			{column: "title", typ: "varchar(100)"},
			{column: "content", typ: "text"},
			{column: "priority", typ: "int", deflt: ptr("3")},
			{column: "due_date", typ: "date", null: true},
			{column: "estimated_time", typ: "int", null: true},
			{column: "status", typ: "int", deflt: ptr("0")},
			{column: "memo", typ: "text", null: true},
			{column: "completed_at", typ: "datetime(6)", null: true},
		}, fks: map[string][2]string{
			"fk_rails_4d2a9e4d7e": {"user_id", "users"},
			"fk_rails_b118ee2886": {"goal_id", "goals"},
		}},
		{table: "task_units", columns: []usersColumn{
			{column: "task_id", typ: "bigint"},
			{column: "unit_id", typ: "bigint"},
		}, uniques: []string{"task_id,unit_id"}, fks: map[string][2]string{
			"fk_rails_6b97036463": {"task_id", "tasks"},
			"fk_rails_0f875a0717": {"unit_id", "units"},
		}},
	}
	for i := range tables {
		tables[i].columns = append(tables[i].columns, common...)
	}

	return tables
}
