package gormrepo

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
)

// mysqlDuplicateEntry は、MySQLの一意制約違反のエラー番号です。
const mysqlDuplicateEntry = 1062

// emailKeySuffix は、メールアドレスの一意インデックスの違反を示すエラーメッセージの末尾です
// （例: Duplicate entry '...' for key 'users.index_users_on_email'）。
const emailKeySuffix = "index_users_on_email'"

// Create は、アカウントを作成します。activated_at は設定しません。
// jti は CreateAccountParams に無いため、本メソッドが UUID v4 を生成して設定します。
// メールアドレスの重複は ErrEmailAlreadyTaken へ変換します。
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
		return nil, convertEmailDuplicate(err, "アカウントの作成に失敗しました")
	}

	return toEntity(model)
}

// ActivateProvisionalAccount は、仮アカウントを入力内容で更新し、activated_at を設定します。
// メールアドレスの重複は ErrEmailAlreadyTaken へ変換します。
func (r *accountRepository) ActivateProvisionalAccount(
	ctx context.Context,
	accountID uint,
	params repository.ActivateAccountParams,
) error {
	err := r.conn(ctx).Model(&UserModel{}).Where("id = ?", accountID).Updates(map[string]any{
		"email":                   params.Email.String(),
		"encrypted_password":      params.PasswordHash,
		"name":                    params.Name,
		"name_kana":               params.NameKana,
		"activated_at":            params.ActivatedAt,
		"password_reset_required": false,
	}).Error
	if err != nil {
		return convertEmailDuplicate(err, "仮アカウントの有効化に失敗しました")
	}

	return nil
}

// UpdateJTI は、jti のみを更新します。
func (r *accountRepository) UpdateJTI(ctx context.Context, accountID uint, newJTI string) error {
	return r.update(ctx, accountID, map[string]any{"jti": newJTI}, "jtiの更新に失敗しました")
}

// SaveResetToken は、リセットトークンのダイジェストと発行日時を保存します。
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

// UpdatePasswordAndConsumeResetToken は、パスワードハッシュの更新・リセットトークンのクリア・
// 招待状態の反映を、1回のUPDATEで行います。
// 条件に tokenDigest を含めるため、同じトークンで同時に2回呼ばれても、先に更新した側がトークンを
// クリアし、後の側は条件に一致せず0行になります（consumed が false）。
func (r *accountRepository) UpdatePasswordAndConsumeResetToken(
	ctx context.Context,
	accountID uint,
	tokenDigest string,
	newPasswordHash string,
	passwordResetRequired bool,
) (bool, error) {
	result := r.conn(ctx).Model(&UserModel{}).
		Where("id = ? AND reset_password_token = ?", accountID, tokenDigest).
		Updates(map[string]any{
			"encrypted_password":      newPasswordHash,
			"reset_password_token":    nil,
			"reset_password_sent_at":  nil,
			"password_reset_required": passwordResetRequired,
		})
	if result.Error != nil {
		return false, fmt.Errorf("パスワードの更新に失敗しました: %w", result.Error)
	}

	return result.RowsAffected > 0, nil
}

func (r *accountRepository) update(
	ctx context.Context,
	accountID uint,
	values map[string]any,
	failureMessage string,
) error {
	err := r.conn(ctx).Model(&UserModel{}).Where("id = ?", accountID).Updates(values).Error
	if err != nil {
		return fmt.Errorf("%s: %w", failureMessage, err)
	}

	return nil
}

// convertEmailDuplicate は、メールアドレスの一意制約違反を ErrEmailAlreadyTaken へ変換します。
// jti・生徒コードなど他の一意制約違反は、メールアドレスの重複として扱いません。
func convertEmailDuplicate(err error, message string) error {
	var mysqlErr *mysqldriver.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry &&
		strings.HasSuffix(mysqlErr.Message, emailKeySuffix) {
		return domainerrors.ErrEmailAlreadyTaken
	}

	return fmt.Errorf("%s: %w", message, err)
}

// newJTI は、UUID v4 形式の jti を crypto/rand で生成します。
func newJTI() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("jtiの生成に失敗しました: %w", err)
	}

	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}
