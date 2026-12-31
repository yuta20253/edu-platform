// Package entity は authentication Context の Entity を定義します。
package entity

import (
	"errors"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// PasswordResetToken は発行中のパスワードリセットトークンです。
// 生のトークンは持たず、そのダイジェストのみを保持します。
type PasswordResetToken struct {
	TokenDigest string
	IssuedAt    time.Time
}

// NewPasswordResetToken は発行直後のトークンを生成します。ダイジェストが空の場合はエラーです。
func NewPasswordResetToken(tokenDigest string, issuedAt time.Time) (*PasswordResetToken, error) {
	if tokenDigest == "" {
		return nil, errors.New("リセットトークンのダイジェストが空です")
	}

	return &PasswordResetToken{TokenDigest: tokenDigest, IssuedAt: issuedAt}, nil
}

// IsValid は、現在、有効期間内かを返します。
//
// 引数:
//   - now: 現在日時
//   - period: 有効期間
//
// 戻り値:
//   - bool: 有効期間内なら真
func (t *PasswordResetToken) IsValid(
	now time.Time,
	period valueobject.ResetTokenValidityPeriod,
) bool {
	return !period.IsExpired(t.IssuedAt, now)
}
