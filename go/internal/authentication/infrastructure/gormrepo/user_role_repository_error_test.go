package gormrepo_test

import (
	"context"
	"strings"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
)

func TestUserRoleRepository_FindByName_RowMissing(t *testing.T) {
	db, refs := setupTestDB(t)
	if err := db.Exec("DELETE FROM user_roles WHERE id = ?", refs.roles[1]).Error; err != nil {
		t.Skipf("user_roles の行を消せないため検証できません: %v", err)
	}

	repo := gormrepo.NewUserRoleRepository(db)

	id, found, err := repo.FindByName(context.Background(), "student")
	if err != nil || id != 0 || found {
		t.Errorf("FindByName() = (%d, %v, %v), want (0, false, nil)", id, found, err)
	}
}

func TestUserRoleRepository_DBError(t *testing.T) {
	repo := gormrepo.NewUserRoleRepository(openClosedDB(t))
	ctx := context.Background()

	tests := []struct {
		name string
		call func() error
	}{
		{name: "FindByNameはDBエラーをラップして返す", call: func() error {
			_, _, err := repo.FindByName(ctx, "student")
			return err
		}},
		{name: "FindByIDはDBエラーをラップして返す", call: func() error {
			_, _, err := repo.FindByID(ctx, 1)
			return err
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil || !strings.Contains(err.Error(), "ロールの検索に失敗しました") {
				t.Errorf("error = %v, want ロールの検索に失敗しました", err)
			}
		})
	}
}
