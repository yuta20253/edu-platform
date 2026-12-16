package entity

import (
	"errors"
	"time"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
)

// RotateJTI はログアウト時に jti をローテーションし、以前のセッションを無効化します。
func (a *Account) RotateJTI(newJTI string) error {
	if newJTI == "" {
		return errors.New("jtiが空です")
	}

	a.JTI = newJTI

	return nil
}

// UpdatePasswordHash はパスワードリセット成功時にハッシュを更新します。
func (a *Account) UpdatePasswordHash(newHash string) error {
	if newHash == "" {
		return errors.New("パスワードハッシュが空です")
	}

	a.PasswordHash = newHash

	return nil
}

// IssuePasswordResetToken はリセットトークン（のダイジェスト）を発行し保持します。
func (a *Account) IssuePasswordResetToken(tokenDigest string, issuedAt time.Time) error {
	token, err := NewPasswordResetToken(tokenDigest, issuedAt)
	if err != nil {
		return err
	}

	a.ResetToken = token

	return nil
}

// ConsumePasswordResetToken はリセットトークンを消費済み（nil）にします。
// 未発行の場合は ErrResetTokenNotIssued を返します。
func (a *Account) ConsumePasswordResetToken() error {
	if a.ResetToken == nil {
		return domainerrors.ErrResetTokenNotIssued
	}

	a.ResetToken = nil

	return nil
}
