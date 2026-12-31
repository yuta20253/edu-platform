package entity

import (
	"errors"
	"time"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// RotateJTI は、ログアウト時に jti をローテーションします。
//
// 概要:
// 以前のセッションを無効化します。
//
// 引数:
//   - newJTI: 新しい jti
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - jti が空のエラー: newJTI が空
func (a *Account) RotateJTI(newJTI string) error {
	if newJTI == "" {
		return errors.New("jtiが空です")
	}

	a.JTI = newJTI

	return nil
}

// UpdatePasswordHash は、パスワードリセット成功時にハッシュを更新します。
//
// 引数:
//   - newHash: 新しいハッシュ
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ハッシュが空のエラー: newHash が空
func (a *Account) UpdatePasswordHash(newHash string) error {
	if newHash == "" {
		return errors.New("パスワードハッシュが空です")
	}

	a.PasswordHash = newHash

	return nil
}

// IssuePasswordResetToken は、リセットトークン（のダイジェスト）を発行し保持します。
//
// 引数:
//   - tokenDigest: トークンのダイジェスト
//   - issuedAt: 発行日時
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ダイジェストが空のエラー: tokenDigest が空
func (a *Account) IssuePasswordResetToken(tokenDigest string, issuedAt time.Time) error {
	token, err := NewPasswordResetToken(tokenDigest, issuedAt)
	if err != nil {
		return err
	}

	a.ResetToken = token

	return nil
}

// ConsumePasswordResetToken は、リセットトークンを消費済み（nil）にします。
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrResetTokenNotIssued: 未発行
func (a *Account) ConsumePasswordResetToken() error {
	if a.ResetToken == nil {
		return domainerrors.ErrResetTokenNotIssued
	}

	a.ResetToken = nil

	return nil
}

// CompleteInvitation は、招待待ちを解消して招待完了へ遷移させます。
//
// 概要:
// パスワード設定の成功時に呼びます。
// roleName が admin・teacher・student のいずれかの場合に PasswordResetRequired を偽にします。
// 既に偽の場合も変化しません。エラーの場合は状態を変更しません。ActivatedAt は変更しません。
//
// 引数:
//   - roleName: ロール名
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ロール名が空のエラー: roleName が空
//   - ErrInvalidRole: 想定外のロール名（guardian を含む）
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

// Activate は、仮登録状態から有効化済み状態へ遷移させます。
//
// 概要:
// 氏名等の反映は本メソッドの責務ではありません。
//
// 引数:
//   - now: 有効化日時
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrProvisionalAccountAlreadyActivated: 仮登録でない
func (a *Account) Activate(now time.Time) error {
	if !a.IsProvisional() {
		return domainerrors.ErrProvisionalAccountAlreadyActivated
	}

	a.ActivatedAt = &now
	a.PasswordResetRequired = false

	return nil
}
