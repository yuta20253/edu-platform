package gormrepo_test

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
)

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
