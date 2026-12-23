package application_test

import (
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// mustBegin は、profile のテストで使うテーブルを用意し、ロールバックされるトランザクションを返します。
func mustBegin(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.UserPersonalInfos)

	return testdb.Begin(t, db)
}

// insertUser は、users に1行を挿入して id を返します。values で列を上書きできます。
func insertUser(t *testing.T, tx *gorm.DB, values map[string]any) uint {
	t.Helper()

	row := map[string]any{
		"email":              "u" + testdb.Unique(t) + "@example.com",
		"encrypted_password": "x",
		"jti":                testdb.Unique(t),
		"name":               "山田 太郎",
		"name_kana":          "ヤマダ タロウ",
	}
	for k, v := range values {
		row[k] = v
	}

	return testdb.Insert(t, tx, testdb.Users, row)
}

// insertGrade は、高校・学年を作って学年の id を返します。
func insertGrade(t *testing.T, tx *gorm.DB, year int) uint {
	t.Helper()

	u := testdb.Unique(t)
	prefID := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + u})
	schoolID := testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"name": "高校" + u, "prefecture_id": prefID,
	})

	return testdb.Insert(t, tx, testdb.Grades, map[string]any{
		"high_school_id": schoolID, "year": year,
	})
}

// insertSchoolClass は、学級を作って id を返します。
func insertSchoolClass(t *testing.T, tx *gorm.DB, gradeID uint) uint {
	t.Helper()

	return testdb.Insert(t, tx, testdb.SchoolClasses, map[string]any{
		"grade_id": gradeID, "name": "組" + testdb.Unique(t),
	})
}

// insertPersonalInfo は、user_personal_infos に1行を挿入して id を返します。
func insertPersonalInfo(t *testing.T, tx *gorm.DB, userID uint, values map[string]any) uint {
	t.Helper()

	row := map[string]any{"user_id": userID}
	for k, v := range values {
		row[k] = v
	}

	return testdb.Insert(t, tx, testdb.UserPersonalInfos, row)
}

// userRow は、users のうち検証に使う列です。
type userRow struct {
	Name      string
	NameKana  string
	AddressID *uint
	Email     string
	Jti       string
	UpdatedAt time.Time
}

func mustUserRow(t *testing.T, tx *gorm.DB, id uint) userRow {
	t.Helper()

	var row userRow
	err := tx.Raw(
		"SELECT name, name_kana, address_id, email, jti, updated_at FROM users WHERE id = ?", id,
	).Scan(&row).Error
	if err != nil {
		t.Fatalf("usersの行の取得に失敗しました: %v", err)
	}

	return row
}

// infoRow は、user_personal_infos のうち検証に使う列です。gender は整数のまま読みます。
type infoRow struct {
	ID          uint
	UserID      uint
	PhoneNumber *string
	Birthday    *time.Time
	Gender      *int
	DeletedAt   *time.Time
	UpdatedAt   time.Time
}

func mustInfoRows(t *testing.T, tx *gorm.DB, userID uint) []infoRow {
	t.Helper()

	var rows []infoRow
	err := tx.Raw(
		"SELECT id, user_id, phone_number, birthday, gender, deleted_at, updated_at"+
			" FROM user_personal_infos WHERE user_id = ? ORDER BY id", userID,
	).Scan(&rows).Error
	if err != nil {
		t.Fatalf("user_personal_infosの行の取得に失敗しました: %v", err)
	}

	return rows
}

// insertAddress は、住所を作って id を返します。
func insertAddress(t *testing.T, tx *gorm.DB) uint {
	t.Helper()

	prefID := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + testdb.Unique(t)})

	return testdb.Insert(t, tx, testdb.Addresses, map[string]any{
		"prefecture_id": prefID, "postal_code": "060-0001", "city": "市",
	})
}
