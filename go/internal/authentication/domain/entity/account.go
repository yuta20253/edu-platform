package entity

import (
	"errors"
	"time"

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

// NewAccountInput は NewAccount の入力です。ResetToken は含みません（生成後に設定します）。
type NewAccountInput struct {
	ID                    uint
	Email                 valueobject.Email
	PasswordHash          string
	UserRoleID            uint
	JTI                   string
	HighSchoolID          *uint
	GradeID               *uint
	StudentNumber         *valueobject.StudentNumber
	PasswordResetRequired bool
	ActivatedAt           *time.Time
	DeletedAt             *time.Time
}

// NewAccount は不変条件を満たした Account を生成します。
// Email が空（valueobject.Email のゼロ値）、PasswordHash が空、UserRoleID が0、
// PasswordResetRequired が真かつ ActivatedAt が非nilのいずれかの場合はエラーを返します。
// ID が0（未保存の Account）は許します。
func NewAccount(in NewAccountInput) (*Account, error) {
	if in.Email.String() == "" {
		return nil, errors.New("メールアドレスが空です")
	}

	if in.PasswordHash == "" {
		return nil, errors.New("パスワードハッシュが空です")
	}

	if in.UserRoleID == 0 {
		return nil, errors.New("ロールIDが0です")
	}

	if in.PasswordResetRequired && in.ActivatedAt != nil {
		return nil, errors.New("有効化済みのアカウントに招待待ちのフラグが残っています")
	}

	return &Account{
		ID:                    in.ID,
		Email:                 in.Email,
		PasswordHash:          in.PasswordHash,
		UserRoleID:            in.UserRoleID,
		JTI:                   in.JTI,
		HighSchoolID:          in.HighSchoolID,
		GradeID:               in.GradeID,
		StudentNumber:         in.StudentNumber,
		PasswordResetRequired: in.PasswordResetRequired,
		ActivatedAt:           in.ActivatedAt,
		DeletedAt:             in.DeletedAt,
	}, nil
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
