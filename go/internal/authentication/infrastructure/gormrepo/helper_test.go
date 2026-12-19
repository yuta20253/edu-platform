package gormrepo_test

import (
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// refs は、テストで用意した参照先の行のIDです。roles は user_roles.name の整数がキーです。
type refs struct {
	roles      map[int32]uint
	highSchool uint
	grade      uint
}

// setup は、users と参照先のテーブルを用意し、このテスト専用のトランザクションを返します。
// ロール4件（admin=0・student=1・teacher=2・guardian=3）と、高校・学年を作ります。
// トランザクションはテストの終了時にロールバックされます。
func setup(t *testing.T) (*gorm.DB, refs) {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Users)

	tx := testdb.Begin(t, db)
	r := refs{roles: map[int32]uint{}}

	for _, name := range []int32{0, 1, 2, 3} {
		r.roles[name] = findOrInsertRole(t, tx, name)
	}

	suffix := testdb.Unique(t)
	prefecture := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + suffix})
	r.highSchool = testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"name": "高校" + suffix, "prefecture_id": prefecture, "school_code": "S" + suffix,
	})
	r.grade = testdb.Insert(t, tx, testdb.Grades, map[string]any{
		"high_school_id": r.highSchool, "year": 1,
	})

	return tx, r
}

// findOrInsertRole は、user_roles.name が一意なため、既にある行は作り直さずそのIDを返します。
func findOrInsertRole(t *testing.T, tx *gorm.DB, name int32) uint {
	t.Helper()

	var ids []uint
	if err := tx.Raw("SELECT id FROM user_roles WHERE name = ?", name).Scan(&ids).Error; err != nil {
		t.Fatalf("ロールの検索に失敗しました: %v", err)
	}
	if len(ids) > 0 {
		return ids[0]
	}

	return testdb.Insert(t, tx, testdb.UserRoles, map[string]any{"name": name})
}

// insertUser は users に1行を作り、そのIDを返します。
// values で指定しない必須の列は、一意な値で補います（ロールは student）。
func insertUser(t *testing.T, tx *gorm.DB, r refs, values map[string]any) uint {
	t.Helper()

	suffix := testdb.Unique(t)
	row := map[string]any{
		"email":              "user" + suffix + "@example.com",
		"encrypted_password": "hash",
		"jti":                "jti-" + suffix,
		"user_role_id":       r.roles[1],
	}
	for column, value := range values {
		row[column] = value
	}

	return testdb.Insert(t, tx, testdb.Users, row)
}

// reload は、users の行を取り直します。
func reload(t *testing.T, tx *gorm.DB, id uint) gormrepo.UserModel {
	t.Helper()

	var m gormrepo.UserModel
	if err := tx.Take(&m, id).Error; err != nil {
		t.Fatalf("ユーザーの取得に失敗しました: %v", err)
	}

	return m
}

func mustEmail(t *testing.T, raw string) valueobject.Email {
	t.Helper()

	email, err := valueobject.NewEmail(raw)
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}

	return email
}
