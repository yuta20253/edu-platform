package service

import (
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// PasswordResetLifecyclePolicy は、リセットトークンが消費（パスワード更新）できる状態かを判定します。
type PasswordResetLifecyclePolicy struct{}

// CanConsume は、token を消費できるなら nil を返します。
// 未発行（token が nil）は ErrResetTokenNotIssued、期限切れは ErrResetTokenExpired です。
func (PasswordResetLifecyclePolicy) CanConsume(
	token *entity.PasswordResetToken,
	now time.Time,
	period valueobject.ResetTokenValidityPeriod,
) error {
	if token == nil {
		return domainerrors.ErrResetTokenNotIssued
	}

	if !token.IsValid(now, period) {
		return domainerrors.ErrResetTokenExpired
	}

	return nil
}
