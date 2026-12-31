package service

import (
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// PasswordResetLifecyclePolicy は、リセットトークンが消費（パスワード更新）できる状態かを判定します。
type PasswordResetLifecyclePolicy struct{}

// CanConsume は、token を消費できるかを判定します。
//
// 引数:
//   - token: リセットトークン
//   - now: 現在日時
//   - period: 有効期間
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrResetTokenNotIssued: 未発行（token が nil）
//   - ErrResetTokenExpired: 期限切れ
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
