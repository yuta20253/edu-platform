package gormrepo

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

var errNotImplemented = errors.New("未実装")

type accountRepository struct {
	db *gorm.DB
}

// NewAccountRepository は users を読み書きする AccountRepository を返します。
func NewAccountRepository(db *gorm.DB) repository.AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) FindByID(context.Context, uint) (*entity.Account, error) {
	return nil, errNotImplemented
}

func (r *accountRepository) FindByEmail(context.Context, valueobject.Email) (*entity.Account, error) {
	return nil, errNotImplemented
}

func (r *accountRepository) FindByResetToken(context.Context, string) (*entity.Account, error) {
	return nil, errNotImplemented
}

func (r *accountRepository) FindByStudentNumber(context.Context, string) (*entity.Account, error) {
	return nil, errNotImplemented
}
