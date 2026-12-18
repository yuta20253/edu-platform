package entity

import (
	"errors"
	"time"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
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

// CompleteInvitation はパスワード設定の成功時に、招待待ちを解消して招待完了へ遷移させます。
// roleName が admin・teacher・student のいずれかの場合に PasswordResetRequired を偽にします。
// 既に偽の場合も変化しません。roleName が空の場合はエラーを、それ以外の想定外のロール名
// （guardian を含む）の場合は ErrInvalidRole を返し、いずれも状態を変更しません。
// ActivatedAt は変更しません。
func (a *Account) CompleteInvitation(roleName string) error {
	if roleName == "" {
		return errors.New("ロール名が空です")
	}

	switch roleName {
	case valueobject.RoleNameAdmin, valueobject.RoleNameTeacher, valueobject.RoleNameStudent:
		a.PasswordResetRequired = false

		return nil
	default:
		return domainerrors.ErrInvalidRole
	}
}

// Activate は仮登録状態から有効化済み状態へ遷移させます。
// 仮登録でない場合は ErrProvisionalAccountAlreadyActivated を返します。
// 氏名等の反映は本メソッドの責務ではありません。
func (a *Account) Activate(now time.Time) error {
	if !a.IsProvisional() {
		return domainerrors.ErrProvisionalAccountAlreadyActivated
	}

	a.ActivatedAt = &now
	a.PasswordResetRequired = false

	return nil
}
