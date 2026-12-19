package gormrepo

import (
	"context"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
)

type userRoleRepository struct {
	db *gorm.DB
}

// NewUserRoleRepository は user_roles を読む UserRoleRepository を返します。
func NewUserRoleRepository(db *gorm.DB) repository.UserRoleRepository {
	return &userRoleRepository{db: db}
}

func (r *userRoleRepository) FindByName(context.Context, string) (uint, bool, error) {
	return 0, false, nil
}

func (r *userRoleRepository) FindByID(context.Context, uint) (string, bool, error) {
	return "", false, nil
}
