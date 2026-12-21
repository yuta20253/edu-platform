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
	FindByResetToken(ctx context.Context, tokenDigest string) (*entity.Account, error)
	// FindByStudentNumber は生徒コードで仮アカウントを検索します。退会済みを除外します。
	FindByStudentNumber(ctx context.Context, studentNumber string) (*entity.Account, error)
	// Create はアカウントを新規作成します（自己登録のみ）。activated_at は設定しません。
	// メールアドレスの重複は ErrEmailAlreadyTaken を返します。
	Create(ctx context.Context, params CreateAccountParams) (*entity.Account, error)
	// ActivateProvisionalAccount は仮アカウントを入力内容で更新し、activated_at を設定します。
	// 既に有効化済み（または退会済み）で更新されなかった場合は ErrProvisionalAccountAlreadyActivated を返します。
	ActivateProvisionalAccount(ctx context.Context, accountID uint, params ActivateAccountParams) error
	// UpdateJTI は jti を更新します。
	UpdateJTI(ctx context.Context, accountID uint, newJTI string) error
	// SaveResetToken はリセットトークンのダイジェストと発行日時を保存します。
	SaveResetToken(ctx context.Context, accountID uint, tokenDigest string, issuedAt time.Time) error
	// UpdatePasswordAndConsumeResetToken はパスワードハッシュの更新・リセットトークンのクリア・
	// 招待状態の反映を1回の更新で行います。tokenDigest がまだ保存されている（未消費の）場合だけ
	// 更新し、更新した行が無ければ consumed は false です（同じトークンの二重使用を防ぐ）。
	UpdatePasswordAndConsumeResetToken(
		ctx context.Context,
		accountID uint,
		tokenDigest string,
		newPasswordHash string,
		passwordResetRequired bool,
	) (consumed bool, err error)
}
