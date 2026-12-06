package gormrepo_test

import (
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// testRefs はテストで作成した参照先の行のIDです。roles は user_roles.name の整数がキーです。
type testRefs struct {
	roles      map[int32]uint
	highSchool uint
	grade      uint
}

// setupTestDB はテスト用のテーブルを用意し、このテスト専用のトランザクションを返します。
// ロール4件と高校・学年を作成します。トランザクションはテストの終了時にロールバックされます。
func setupTestDB(t *testing.T) (*gorm.DB, testRefs) {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Prefectures, testdb.HighSchools, testdb.Grades,
		testdb.Addresses, testdb.SchoolClasses, testdb.UserRoles, testdb.Users)

	tx := testdb.Begin(t, db)

	return tx, createRefs(t, tx)
}

// createRefs はロール4件と、高校・学年を作成します。
// user_roles.name は一意なため、既にある行は作り直さずそのIDを使います。
func createRefs(t *testing.T, tx *gorm.DB) testRefs {
	t.Helper()

	now := time.Now().UTC()
	refs := testRefs{roles: map[int32]uint{}}

	for _, name := range []int32{0, 1, 2, 3} {
		refs.roles[name] = findOrInsertRole(t, tx, name, now)
	}

	suffix := testdb.Unique(t)
	pref := mustInsert(t, tx, "INSERT INTO prefectures (name, created_at, updated_at) "+
		"VALUES (?, ?, ?)", "県"+suffix, now, now)
	refs.highSchool = mustInsert(t, tx, "INSERT INTO high_schools "+
		"(name, prefecture_id, school_code, created_at, updated_at) VALUES (?, ?, ?, ?, ?)",
		"高校"+suffix, pref, "S"+suffix, now, now)
	refs.grade = mustInsert(t, tx,
		"INSERT INTO grades (high_school_id, year, created_at, updated_at) VALUES (?, ?, ?, ?)",
		refs.highSchool, 1, now, now)

	return refs
}

func findOrInsertRole(t *testing.T, tx *gorm.DB, name int32, now time.Time) uint {
	t.Helper()

	var ids []uint
	if err := tx.Raw("SELECT id FROM user_roles WHERE name = ?", name).Scan(&ids).Error; err != nil {
		t.Fatalf("ロールの検索に失敗しました: %v", err)
	}

	if len(ids) > 0 {
		return ids[0]
	}

	return mustInsert(t, tx,
		"INSERT INTO user_roles (name, created_at, updated_at) VALUES (?, ?, ?)", name, now, now)
}

func mustInsert(t *testing.T, tx *gorm.DB, query string, args ...any) uint {
	t.Helper()

	if err := tx.Exec(query, args...).Error; err != nil {
		t.Fatalf("行の作成に失敗しました(%s): %v", query, err)
	}

	var id uint
	if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; err != nil {
		t.Fatalf("作成した行のIDの取得に失敗しました: %v", err)
	}

	return id
}
