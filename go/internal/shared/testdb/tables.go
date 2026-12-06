package testdb

import (
	"testing"

	"gorm.io/gorm"
)

// Table はテスト専用DBに作るテーブルの名前と定義（CREATE TABLE IF NOT EXISTS）です。
// 定義はRailsの db/schema.rb と同じ列・NULL可否・既定値・一意制約・外部キーを持ちます。
type Table struct {
	Name string
	DDL  string
}

const tableOptions = " ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci"

// CreateTables は指定したテーブルを、指定した順に作成します。
// 外部キーの参照先を先に指定してください。テストのトランザクション（Begin）より前に呼びます。
func CreateTables(t testing.TB, db *gorm.DB, tables ...Table) {
	t.Helper()

	for _, table := range tables {
		if err := db.Exec(table.DDL).Error; err != nil {
			t.Fatalf("テーブル %s の作成に失敗しました: %v", table.Name, err)
		}
	}
}

// Prefectures は prefectures テーブルです。
var Prefectures = Table{Name: "prefectures", DDL: "CREATE TABLE IF NOT EXISTS prefectures (" +
	"id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, " +
	"name varchar(255) NOT NULL, " +
	"created_at datetime(6) NOT NULL, updated_at datetime(6) NOT NULL, " +
	"UNIQUE KEY index_prefectures_on_name (name))" + tableOptions}

// HighSchools は high_schools テーブルです（prefectures が必要です）。
var HighSchools = Table{Name: "high_schools", DDL: "CREATE TABLE IF NOT EXISTS high_schools (" +
	"id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, " +
	"name varchar(50) NOT NULL, " +
	"created_at datetime(6) NOT NULL, updated_at datetime(6) NOT NULL, " +
	"prefecture_id bigint NOT NULL, school_code varchar(255), " +
	"csv_managed tinyint(1) NOT NULL DEFAULT 0, " +
	"UNIQUE KEY index_high_schools_on_name_and_prefecture_id (name, prefecture_id), " +
	"KEY index_high_schools_on_prefecture_id (prefecture_id), " +
	"UNIQUE KEY index_high_schools_on_school_code (school_code), " +
	"CONSTRAINT fk_rails_high_schools_prefecture FOREIGN KEY (prefecture_id) " +
	"REFERENCES prefectures (id))" + tableOptions}

// Grades は grades テーブルです（high_schools が必要です）。
var Grades = Table{Name: "grades", DDL: "CREATE TABLE IF NOT EXISTS grades (" +
	"id bigint NOT NULL AUTO_INCREMENT PRIMARY KEY, " +
	"high_school_id bigint NOT NULL, year int NOT NULL, " +
	"created_at datetime(6) NOT NULL, updated_at datetime(6) NOT NULL, " +
	"UNIQUE KEY index_grades_on_high_school_id_and_year (high_school_id, year), " +
	"KEY index_grades_on_high_school_id (high_school_id), " +
	"CONSTRAINT fk_rails_grades_high_school FOREIGN KEY (high_school_id) " +
	"REFERENCES high_schools (id))" + tableOptions}
