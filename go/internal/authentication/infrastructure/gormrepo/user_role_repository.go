package gormrepo

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// roleNames は user_roles.name の整数とロール名の対応です。
// guardian(3) は対象外のため含めません（found == false になります）。
var roleNames = map[int32]string{0: "admin", 1: "student", 2: "teacher"}

type userRoleRepository struct {
	db *gorm.DB
}

// NewUserRoleRepository は user_roles を読む UserRoleRepository を返します。
func NewUserRoleRepository(db *gorm.DB) repository.UserRoleRepository {
	return &userRoleRepository{db: db}
}

// FindByName はロール名からIDを返します。student・teacher・admin 以外は found == false です。
func (r *userRoleRepository) FindByName(
	ctx context.Context,
	name string,
) (uint, bool, error) {
	for number, roleName := range roleNames {
		if roleName != name {
			continue
		}

		var model UserRoleModel

		err := gormtx.DBFromContext(ctx, r.db).Where("name = ?", number).Take(&model).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, false, nil
		}

		if err != nil {
			return 0, false, fmt.Errorf("ロールの検索に失敗しました: %w", err)
		}

		return model.ID, true, nil
	}

	return 0, false, nil
}

// FindByID はIDからロール名を返します。student・teacher・admin 以外は found == false です。
func (r *userRoleRepository) FindByID(ctx context.Context, id uint) (string, bool, error) {
	var model UserRoleModel

	err := gormtx.DBFromContext(ctx, r.db).Where("id = ?", id).Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, nil
	}

	if err != nil {
		return "", false, fmt.Errorf("ロールの検索に失敗しました: %w", err)
	}

	name, ok := roleNames[model.Name]

	return name, ok, nil
}
