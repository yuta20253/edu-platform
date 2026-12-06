package entity

import (
	"errors"
	"time"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// Account は認証の主体（users テーブルの1行）です。
// 氏名・氏名カナはAggregateの境界外のため持ちません（Repositoryの入力で受け渡します）。
type Account struct {
	ID           uint
	Email        valueobject.Email
	PasswordHash string
	UserRoleID   uint
	// JTI は現在有効なセッション識別子です。
	JTI           string
	HighSchoolID  *uint
	GradeID       *uint
	StudentNumber *valueobject.StudentNumber
	// PasswordResetRequired が true の間は「招待待ち」です。ActivatedAt が未設定なら「仮登録」でもあります。
	PasswordResetRequired bool
	// ActivatedAt は生徒コードによる仮アカウントの有効化（Activate）でのみ設定します。
	// 通常登録（自己登録）では設定しません。
	ActivatedAt *time.Time
	DeletedAt   *time.Time
	// ResetToken は発行中のパスワードリセットトークンです（未発行時はnil）。
	ResetToken *PasswordResetToken
}

// NewAccount は不変条件を満たした Account を生成します。
// PasswordHash が空、UserRoleID が0、PasswordResetRequired が真かつ ActivatedAt が非nilの
// いずれかの場合はエラーを返します。
func NewAccount(
	id uint,
	email valueobject.Email,
	passwordHash string,
	userRoleID uint,
	jti string,
	highSchoolID, gradeID *uint,
	studentNumber *valueobject.StudentNumber,
	passwordResetRequired bool,
	activatedAt *time.Time,
	deletedAt *time.Time,
) (*Account, error) {
	if passwordHash == "" {
		return nil, errors.New("パスワードハッシュが空です")
	}

	if userRoleID == 0 {
		return nil, errors.New("ロールIDが0です")
	}

	if passwordResetRequired && activatedAt != nil {
		return nil, errors.New("有効化済みのアカウントに招待待ちのフラグが残っています")
	}

	return &Account{
		ID:                    id,
		Email:                 email,
		PasswordHash:          passwordHash,
		UserRoleID:            userRoleID,
		JTI:                   jti,
		HighSchoolID:          highSchoolID,
		GradeID:               gradeID,
		StudentNumber:         studentNumber,
		PasswordResetRequired: passwordResetRequired,
		ActivatedAt:           activatedAt,
		DeletedAt:             deletedAt,
	}, nil
}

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

// HasResetToken はリセットトークンが発行済みかを返します。
func (a *Account) HasResetToken() bool {
	return a.ResetToken != nil
}

// IsProvisional は PasswordResetRequired が真かつ ActivatedAt が未設定かを返します。
func (a *Account) IsProvisional() bool {
	return a.PasswordResetRequired && a.ActivatedAt == nil
}

// IsDeleted は退会（論理削除）済みかを返します。
func (a *Account) IsDeleted() bool {
	return a.DeletedAt != nil
}

// IsInvitationPending は招待待ち（PasswordResetRequired が真）かを返します。
func (a *Account) IsInvitationPending() bool {
	return a.PasswordResetRequired
}

// CompleteInvitation はパスワード設定の成功時に、招待待ちを解消して招待完了へ遷移させます。
// roleName が teacher または student の場合のみ PasswordResetRequired を偽にし、
// それ以外（admin を含む）は変更しません。roleName が空の場合はエラーを返します。
func (a *Account) CompleteInvitation(roleName string) error {
	if roleName == "" {
		return errors.New("ロール名が空です")
	}

	if roleName == valueobject.RoleNameTeacher || roleName == valueobject.RoleNameStudent {
		a.PasswordResetRequired = false
	}

	return nil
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
