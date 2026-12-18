// Package testdb は、テスト専用DBへの接続・Railsのスキーマと同じテーブルの作成・
// テストごとのトランザクションを提供します。
//
// テストからのみimportします。本番コードからは使いません。
package testdb

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	driver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Table は、CreateTables・Insert で扱うテーブルの識別子です。
type Table string

const (
	// Prefectures は prefectures テーブルです。
	Prefectures Table = "prefectures"
	// Addresses は addresses テーブルです。
	Addresses Table = "addresses"
	// HighSchools は high_schools テーブルです。
	HighSchools Table = "high_schools"
	// Grades は grades テーブルです。
	Grades Table = "grades"
)

// RequireDSN は、環境変数 TEST_DATABASE_DSN を返します（Red 用の仮実装。検査は実装で足す）。
func RequireDSN(t testing.TB) string {
	t.Helper()

	return os.Getenv("TEST_DATABASE_DSN")
}

// Open は、環境変数 TEST_DATABASE_DSN のテスト専用DBへ新しい接続を開きます。
// DSNを解釈できない場合や、DB名が "_test" で終わらない場合は t.Fatalf します
// （ホスト名やパスワードなど、DB名以外の "test" では通しません）。接続はテストの終了時に閉じます。
func Open(t testing.TB) *gorm.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	cfg, err := driver.ParseDSN(dsn)
	if err != nil || !strings.HasSuffix(cfg.DBName, "_test") {
		// DSNにはパスワードが含まれるため、文言には出さない
		t.Fatalf("TEST_DATABASE_DSNがテスト用DB（DB名が_testで終わる）を指していません")
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("テスト用DBへの接続に失敗しました: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("テスト用DBの接続の取得に失敗しました: %v", err)
	}
	t.Cleanup(func() {
		// テストが自ら閉じた接続を再度閉じてもエラーにならない
		if err := sqlDB.Close(); err != nil {
			t.Errorf("テスト用DBの接続を閉じられませんでした: %v", err)
		}
	})

	return db
}

// CreateTables は、指定されたテーブルを CREATE TABLE IF NOT EXISTS で作ります。
// 外部キーの参照先のテーブルも含め、参照先から順に作ります。
// MySQLのDDLは暗黙のコミットを起こすため、トランザクションの外で呼びます。
func CreateTables(t testing.TB, db *gorm.DB, tables ...Table) {
	t.Helper()

	var created []Table
	for _, table := range tables {
		created = createTable(t, db, table, created)
	}
}

// createTable は、table の参照先を先に作ってから table を作り、作ったテーブルを created に加えて返します。
func createTable(t testing.TB, db *gorm.DB, table Table, created []Table) []Table {
	t.Helper()

	if slices.Contains(created, table) {
		return created
	}

	ddl, refs := definition(t, table)
	for _, ref := range refs {
		created = createTable(t, db, ref, created)
	}

	if err := db.Exec(ddl).Error; err != nil {
		t.Fatalf("%sの作成に失敗しました: %v", table, err)
	}

	return append(created, table)
}

// tableOptions は、Railsのスキーマと同じ文字コード・照合順序です。
const tableOptions = " ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci"

// 各テーブルの CREATE TABLE 文です。定義はRails側の db/schema.rb と同じにします
// （インデックス名・外部キー名もRailsの命名規則による）。
const (
	prefecturesDDL = "CREATE TABLE IF NOT EXISTS `prefectures` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`name` varchar(255) NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_prefectures_on_name` (`name`)" +
		")" + tableOptions
	addressesDDL = "CREATE TABLE IF NOT EXISTS `addresses` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`postal_code` varchar(8) NOT NULL," +
		"`city` varchar(50) NOT NULL," +
		"`town` varchar(50) DEFAULT NULL," +
		"`street_address` varchar(100) DEFAULT NULL," +
		"`deleted_at` datetime(6) DEFAULT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`prefecture_id` bigint DEFAULT NULL," +
		"PRIMARY KEY (`id`)," +
		"KEY `index_addresses_on_prefecture_id` (`prefecture_id`)," +
		"CONSTRAINT `fk_rails_4d8c0c2714` FOREIGN KEY (`prefecture_id`)" +
		" REFERENCES `prefectures` (`id`)" +
		")" + tableOptions
	highSchoolsDDL = "CREATE TABLE IF NOT EXISTS `high_schools` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`name` varchar(50) NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"`prefecture_id` bigint NOT NULL," +
		"`school_code` varchar(255) DEFAULT NULL," +
		"`csv_managed` tinyint(1) NOT NULL DEFAULT '0'," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_high_schools_on_name_and_prefecture_id` (`name`,`prefecture_id`)," +
		"KEY `index_high_schools_on_prefecture_id` (`prefecture_id`)," +
		"UNIQUE KEY `index_high_schools_on_school_code` (`school_code`)," +
		"CONSTRAINT `fk_rails_be3f977d45` FOREIGN KEY (`prefecture_id`)" +
		" REFERENCES `prefectures` (`id`)" +
		")" + tableOptions
	gradesDDL = "CREATE TABLE IF NOT EXISTS `grades` (" +
		"`id` bigint NOT NULL AUTO_INCREMENT," +
		"`high_school_id` bigint NOT NULL," +
		"`year` int NOT NULL," +
		"`created_at` datetime(6) NOT NULL," +
		"`updated_at` datetime(6) NOT NULL," +
		"PRIMARY KEY (`id`)," +
		"UNIQUE KEY `index_grades_on_high_school_id_and_year` (`high_school_id`,`year`)," +
		"KEY `index_grades_on_high_school_id` (`high_school_id`)," +
		"CONSTRAINT `fk_rails_7385bee23b` FOREIGN KEY (`high_school_id`)" +
		" REFERENCES `high_schools` (`id`)" +
		")" + tableOptions
)

// definition は、table の CREATE TABLE 文と、外部キーの参照先のテーブルを返します。
func definition(t testing.TB, table Table) (string, []Table) {
	t.Helper()

	switch table {
	case Prefectures:
		return prefecturesDDL, nil
	case Addresses:
		return addressesDDL, []Table{Prefectures}
	case HighSchools:
		return highSchoolsDDL, []Table{Prefectures}
	case Grades:
		return gradesDDL, []Table{HighSchools}
	default:
		t.Fatalf("テーブル%sの定義がありません", table)

		return "", nil
	}
}

// Begin は、トランザクションを開始して返します。テストの終了時にロールバックします。
func Begin(t testing.TB, db *gorm.DB) *gorm.DB {
	t.Helper()

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("トランザクションの開始に失敗しました: %v", tx.Error)
	}
	t.Cleanup(func() {
		if err := tx.Rollback().Error; err != nil {
			t.Errorf("トランザクションのロールバックに失敗しました: %v", err)
		}
	})

	return tx
}

// Insert は、table に1行を挿入し、採番された id を返します。
// values に created_at・updated_at が無ければ現在時刻（UTC）を補います。失敗したら t.Fatalf します。
//
// tx には Begin 等で開始したトランザクションを渡します。採番値を SELECT LAST_INSERT_ID() で取るため、
// 接続プール（トランザクションでない *gorm.DB）を渡すと、別の接続の値を読むおそれがあります。
// 列名・テーブル名は検証せずに SQL へ連結するため、テストのリテラルだけを渡します。
func Insert(t testing.TB, tx *gorm.DB, table Table, values map[string]any) uint {
	t.Helper()

	now := time.Now().UTC()
	row := make(map[string]any, len(values)+2)
	row["created_at"] = now
	row["updated_at"] = now
	for column, value := range values {
		row[column] = value
	}

	columns := make([]string, 0, len(row))
	for column := range row {
		columns = append(columns, column)
	}
	slices.Sort(columns)

	quoted := make([]string, 0, len(columns))
	args := make([]any, 0, len(columns))
	for _, column := range columns {
		quoted = append(quoted, "`"+column+"`")
		args = append(args, row[column])
	}

	query := "INSERT INTO `" + string(table) + "` (" + strings.Join(quoted, ",") + ") VALUES (" +
		strings.TrimSuffix(strings.Repeat("?,", len(columns)), ",") + ")"
	if err := tx.Exec(query, args...).Error; err != nil {
		t.Fatalf("%sへの挿入に失敗しました: %v", table, err)
	}

	var id uint
	if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; err != nil {
		t.Fatalf("%sの採番されたidの取得に失敗しました: %v", table, err)
	}

	return id
}

// Unique は、呼ぶたびに異なる8文字の16進文字列を返します。一意制約のある列の値の接尾辞に使います。
func Unique(t testing.TB) string {
	t.Helper()

	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		t.Fatalf("乱数の生成に失敗しました: %v", err)
	}

	return hex.EncodeToString(b)
}
