package gormrepo

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

type accountRepository struct {
	db *gorm.DB
}

// NewAccountRepository は users を読み書きする AccountRepository を返します。
func NewAccountRepository(db *gorm.DB) repository.AccountRepository {
	return &accountRepository{db: db}
}

// conn は、トランザクション中であればそのトランザクションを、そうでなければ db を返します。
func (r *accountRepository) conn(ctx context.Context) *gorm.DB {
	return gormtx.DBFromContext(ctx, r.db)
}

// find は、条件に一致する1件を Account に変換して返します。見つからなければ ErrAccountNotFound です。
func (r *accountRepository) find(
	ctx context.Context,
	query string,
	arg any,
) (*entity.Account, error) {
	var model UserModel

	err := r.conn(ctx).Where(query, arg).Take(&model).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domainerrors.ErrAccountNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("アカウントの検索に失敗しました: %w", err)
	}

	return toEntity(model)
}

// FindByID は、退会済みを除外してIDで検索します。
func (r *accountRepository) FindByID(ctx context.Context, id uint) (*entity.Account, error) {
	return r.find(ctx, "id = ? AND deleted_at IS NULL", id)
}

// FindByEmail は、退会済みを除外してメールアドレスで検索します。
func (r *accountRepository) FindByEmail(
	ctx context.Context,
	email valueobject.Email,
) (*entity.Account, error) {
	return r.find(ctx, "email = ? AND deleted_at IS NULL", email.String())
}

// FindByResetToken は、リセットトークンのダイジェストで検索します。
// Rails現行の検索に合わせ、退会済みを除外しません。
func (r *accountRepository) FindByResetToken(
	ctx context.Context,
	tokenDigest string,
) (*entity.Account, error) {
	return r.find(ctx, "reset_password_token = ?", tokenDigest)
}

// FindByStudentNumber は、退会済みを除外して生徒コードで検索します。
func (r *accountRepository) FindByStudentNumber(
	ctx context.Context,
	studentNumber string,
) (*entity.Account, error) {
	return r.find(ctx, "student_number = ? AND deleted_at IS NULL", studentNumber)
}

// toEntity は、UserModel を Account に変換します。DBに不正な形式の値が入っていた場合はエラーにします。
func toEntity(m UserModel) (*entity.Account, error) {
	email, err := valueobject.NewEmail(m.Email)
	if err != nil {
		return nil, fmt.Errorf("users.email が不正です(id=%d): %w", m.ID, err)
	}

	var studentNumber *valueobject.StudentNumber
	if m.StudentNumber != nil {
		sn, snErr := valueobject.NewStudentNumber(*m.StudentNumber)
		if snErr != nil {
			return nil, fmt.Errorf("users.student_number が不正です(id=%d): %w", m.ID, snErr)
		}

		studentNumber = &sn
	}

	var roleID uint
	if m.UserRoleID != nil {
		roleID = *m.UserRoleID
	}

	account, err := entity.NewAccount(entity.NewAccountInput{
		ID:                    m.ID,
		Email:                 email,
		PasswordHash:          m.EncryptedPassword,
		UserRoleID:            roleID,
		JTI:                   m.JTI,
		HighSchoolID:          m.HighSchoolID,
		GradeID:               m.GradeID,
		StudentNumber:         studentNumber,
		PasswordResetRequired: m.PasswordResetRequired,
		ActivatedAt:           m.ActivatedAt,
		DeletedAt:             m.DeletedAt,
	})
	if err != nil {
		return nil, fmt.Errorf("users の行が不正です(id=%d): %w", m.ID, err)
	}

	if m.ResetPasswordToken != nil && m.ResetPasswordSentAt != nil {
		err = account.IssuePasswordResetToken(*m.ResetPasswordToken, *m.ResetPasswordSentAt)
		if err != nil {
			return nil, fmt.Errorf("リセットトークンが不正です(id=%d): %w", m.ID, err)
		}
	}

	return account, nil
}
