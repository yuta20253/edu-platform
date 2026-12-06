// Package repository は authentication Context の Repository Interface を定義します。
package repository

import (
	"context"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// CreateAccountParams は自己登録によるアカウント作成の入力です。
type CreateAccountParams struct {
	Email        valueobject.Email
	PasswordHash string
	UserRoleID   uint
	HighSchoolID *uint
	GradeID      *uint
	Name         string
	NameKana     string
}

// ActivateAccountParams は仮アカウント有効化の入力です。
type ActivateAccountParams struct {
	Email        valueobject.Email
	PasswordHash string
	Name         string
	NameKana     string
	ActivatedAt  time.Time
}

// AccountRepository は users テーブルのアカウントを読み書きします。
type AccountRepository interface {
	// FindByID はIDで検索します。退会済み・不存在は ErrAccountNotFound を返します。
	FindByID(ctx context.Context, id uint) (*entity.Account, error)
	// FindByEmail はメールアドレスで検索します。退会済み・不存在は ErrAccountNotFound を返します。
	FindByEmail(ctx context.Context, email valueobject.Email) (*entity.Account, error)
	// FindByResetToken はリセットトークンのダイジェストで検索します。退会済みを除外しません。
	// 不存在は ErrAccountNotFound を返します（ErrResetTokenNotFound への変換は検索するUseCaseが行う）。
	FindByResetToken(ctx context.Context, tokenDigest string) (*entity.Account, error)
	// FindByStudentNumber は生徒コードで仮アカウントを検索します。退会済みを除外します。
	// 不存在は ErrAccountNotFound を返します（UseCaseが nil として ProvisionalAccountActivationPolicy へ渡す）。
	FindByStudentNumber(ctx context.Context, studentNumber string) (*entity.Account, error)
	// Create はアカウントを新規作成します（自己登録のみ）。activated_at は設定しません。
	// メールアドレスの重複は ErrEmailAlreadyTaken を返します。
	Create(ctx context.Context, params CreateAccountParams) (*entity.Account, error)
	// ActivateProvisionalAccount は仮アカウントを入力内容で更新し、activated_at を設定します。
	ActivateProvisionalAccount(ctx context.Context, accountID uint, params ActivateAccountParams) error
	// UpdateJTI は jti を更新します。
	UpdateJTI(ctx context.Context, accountID uint, newJTI string) error
	// SaveResetToken はリセットトークンのダイジェストと発行日時を保存します。
	SaveResetToken(ctx context.Context, accountID uint, tokenDigest string, issuedAt time.Time) error
	// UpdatePasswordAndConsumeResetToken はパスワードハッシュの更新・リセットトークンのクリア・
	// 招待状態の反映を1回の更新で行います。
	UpdatePasswordAndConsumeResetToken(
		ctx context.Context,
		accountID uint,
		newPasswordHash string,
		passwordResetRequired bool,
	) error
}
