package gormrepo

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// mysqlDuplicateEntry はMySQLの一意制約違反のエラー番号です。
const mysqlDuplicateEntry = 1062

type accountRepository struct {
	db *gorm.DB
}

// NewAccountRepository は users を読み書きする AccountRepository を返します。
func NewAccountRepository(db *gorm.DB) repository.AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) conn(ctx context.Context) *gorm.DB {
	return gormtx.DBFromContext(ctx, r.db)
}

// find は条件に一致する1件を Entity に変換して返します。見つからない場合は ErrAccountNotFound です。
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

// FindByID は退会済みを除外してIDで検索します。
func (r *accountRepository) FindByID(ctx context.Context, id uint) (*entity.Account, error) {
	return r.find(ctx, "id = ? AND deleted_at IS NULL", id)
}

// FindByEmail は退会済みを除外してメールアドレスで検索します。
func (r *accountRepository) FindByEmail(
	ctx context.Context,
	email valueobject.Email,
) (*entity.Account, error) {
	return r.find(ctx, "email = ? AND deleted_at IS NULL", email.String())
}

// FindByResetToken はリセットトークンのダイジェストで検索します。
// Rails現行の検索に合わせ、退会済みを除外しません。
func (r *accountRepository) FindByResetToken(
	ctx context.Context,
	tokenDigest string,
) (*entity.Account, error) {
	return r.find(ctx, "reset_password_token = ?", tokenDigest)
}

// FindByStudentNumber は退会済みを除外して生徒コードで検索します。
func (r *accountRepository) FindByStudentNumber(
	ctx context.Context,
	studentNumber string,
) (*entity.Account, error) {
	return r.find(ctx, "student_number = ? AND deleted_at IS NULL", studentNumber)
}

// Create はアカウントを作成します。activated_at は設定しません。
// ③に記載なし。users.jti は必須かつ一意だが CreateAccountParams に無いため、本メソッドが
// 乱数（UUID v4形式）で発行する。メールアドレスの重複（MySQLのエラー1062）は
// ErrEmailAlreadyTaken へ変換する（実行計画書 U-12）。
func (r *accountRepository) Create(
	ctx context.Context,
	params repository.CreateAccountParams,
) (*entity.Account, error) {
	jti, err := newJTI()
	if err != nil {
		return nil, err
	}

	model := UserModel{
		Email:             params.Email.String(),
		EncryptedPassword: params.PasswordHash,
		UserRoleID:        &params.UserRoleID,
		JTI:               jti,
		HighSchoolID:      params.HighSchoolID,
		GradeID:           params.GradeID,
		Name:              &params.Name,
		NameKana:          &params.NameKana,
	}

	if err = r.conn(ctx).Create(&model).Error; err != nil {
		return nil, convertWriteError(err, "アカウントの作成に失敗しました")
	}

	return toEntity(model)
}

// ActivateProvisionalAccount は仮アカウントを入力内容で更新し、activated_at を設定します。
func (r *accountRepository) ActivateProvisionalAccount(
	ctx context.Context,
	accountID uint,
	params repository.ActivateAccountParams,
) error {
	return r.update(ctx, accountID, map[string]any{
		"email":                   params.Email.String(),
		"encrypted_password":      params.PasswordHash,
		"name":                    params.Name,
		"name_kana":               params.NameKana,
		"activated_at":            params.ActivatedAt,
		"password_reset_required": false,
	}, "仮アカウントの有効化に失敗しました")
}

// UpdateJTI は jti のみを更新します。
func (r *accountRepository) UpdateJTI(ctx context.Context, accountID uint, newJTI string) error {
	return r.update(ctx, accountID, map[string]any{"jti": newJTI}, "jtiの更新に失敗しました")
}

// SaveResetToken はリセットトークンのダイジェストと発行日時を保存します。
func (r *accountRepository) SaveResetToken(
	ctx context.Context,
	accountID uint,
	tokenDigest string,
	issuedAt time.Time,
) error {
	return r.update(ctx, accountID, map[string]any{
		"reset_password_token":   tokenDigest,
		"reset_password_sent_at": issuedAt,
	}, "リセットトークンの保存に失敗しました")
}

// UpdatePasswordAndConsumeResetToken はパスワードハッシュの更新・リセットトークンのクリア・
// 招待状態の反映を、1回のUPDATEで行います。
func (r *accountRepository) UpdatePasswordAndConsumeResetToken(
	ctx context.Context,
	accountID uint,
	newPasswordHash string,
	passwordResetRequired bool,
) error {
	return r.update(ctx, accountID, map[string]any{
		"encrypted_password":      newPasswordHash,
		"reset_password_token":    nil,
		"reset_password_sent_at":  nil,
		"password_reset_required": passwordResetRequired,
	}, "パスワードの更新に失敗しました")
}

func (r *accountRepository) update(
	ctx context.Context,
	accountID uint,
	values map[string]any,
	failureMessage string,
) error {
	err := r.conn(ctx).Model(&UserModel{}).Where("id = ?", accountID).Updates(values).Error
	if err != nil {
		return convertWriteError(err, failureMessage)
	}

	return nil
}

// convertWriteError はメールアドレスの一意制約違反を ErrEmailAlreadyTaken へ変換します。
// ③に記載なし。jti・生徒コード等の他の一意制約違反は、メールアドレスの重複として扱わない。
func convertWriteError(err error, message string) error {
	var mysqlErr *mysqldriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry &&
		isEmailKey(mysqlErr.Message) {
		return domainerrors.ErrEmailAlreadyTaken
	}

	return fmt.Errorf("%s: %w", message, err)
}

func isEmailKey(message string) bool {
	return strings.Contains(message, "index_users_on_email") ||
		strings.Contains(message, "users.email")
}

// toEntity は UserModel を Account に変換します。DBに不正な値が入っていた場合はエラーにします。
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

	account, err := entity.NewAccount(m.ID, email, m.EncryptedPassword, roleID, m.JTI,
		m.HighSchoolID, m.GradeID, studentNumber, m.PasswordResetRequired, m.ActivatedAt, m.DeletedAt)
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

// newJTI はUUID v4形式のjtiを crypto/rand で生成します。
func newJTI() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("jtiの生成に失敗しました: %w", err)
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
