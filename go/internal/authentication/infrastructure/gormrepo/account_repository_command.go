package gormrepo

import (
	"context"
	"errors"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
)

func (r *accountRepository) Create(
	context.Context, repository.CreateAccountParams,
) (*entity.Account, error) {
	return nil, errNotImplemented
}

func (r *accountRepository) ActivateProvisionalAccount(
	context.Context, uint, repository.ActivateAccountParams,
) error {
	return errNotImplemented
}

func (r *accountRepository) UpdateJTI(context.Context, uint, string) error {
	return errNotImplemented
}

func (r *accountRepository) SaveResetToken(context.Context, uint, string, time.Time) error {
	return errNotImplemented
}

func (r *accountRepository) UpdatePasswordAndConsumeResetToken(
	context.Context, uint, string, string, bool,
) (bool, error) {
	return false, errNotImplemented
}

var errNotImplemented = errors.New("未実装")
