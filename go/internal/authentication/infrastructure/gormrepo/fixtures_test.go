package gormrepo_test

import (
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func ptr[T any](v T) *T { return &v }

// insertUser は users に行を作成します。未指定の必須項目は一意な既定値で補います。
func insertUser(t *testing.T, db *gorm.DB, refs testRefs, m gormrepo.UserModel) gormrepo.UserModel {
	t.Helper()

	suffix := testdb.Unique(t)
	if m.Email == "" {
		m.Email = "user" + suffix + "@example.com"
	}

	if m.JTI == "" {
		m.JTI = "jti-" + suffix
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
