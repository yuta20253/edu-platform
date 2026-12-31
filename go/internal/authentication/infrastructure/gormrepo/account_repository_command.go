package gormrepo

import (
	"context"
	"fmt"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
)

// Create は、アカウントを作成します。
//
// 概要:
// activated_at は設定しません。
// jti は CreateAccountParams に無いため、本メソッドが UUID v4 を生成して設定します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - params: 作成する内容
//
// 戻り値:
//   - *entity.Account: 作成したアカウント
//   - error: 失敗の内容
//
// エラー:
//   - ErrEmailAlreadyTaken: メールアドレスの重複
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
//
// 概要:
// 未有効化・招待待ち（仮アカウントのまま）・退会していない行だけを更新するため、
// 検索から更新までの間に別のリクエストが先に有効化していた場合や、招待リンクでパスワードの設定が
// 済んでいた場合は、何も更新せずエラーにします。
// 元のメールアドレス宛に発行したリセットトークンで有効化後のパスワードを変えられないよう、
// トークンを消します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - accountID: アカウントの識別子
//   - params: 更新する内容
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrProvisionalAccountAlreadyActivated: 更新する行が無かった
//   - ErrEmailAlreadyTaken: メールアドレスの重複
func (r *accountRepository) ActivateProvisionalAccount(
	ctx context.Context,
	accountID uint,
	params repository.ActivateAccountParams,
) error {
	result := r.conn(ctx).Model(&UserModel{}).
		Where("id = ? AND activated_at IS NULL AND password_reset_required = ? AND deleted_at IS NULL",
			accountID, true).
		Updates(map[string]any{
			"email":                   params.Email.String(),
			"encrypted_password":      params.PasswordHash,
			"name":                    params.Name,
			"name_kana":               params.NameKana,
			"activated_at":            params.ActivatedAt,
			"password_reset_required": false,
			"reset_password_token":    nil,
			"reset_password_sent_at":  nil,
		})
	if result.Error != nil {
		return convertEmailDuplicate(result.Error, "仮アカウントの有効化に失敗しました")
	}

	if result.RowsAffected == 0 {
		return domainerrors.ErrProvisionalAccountAlreadyActivated
	}

	return nil
}

// UpdateJTI は、jti のみを更新します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - accountID: アカウントの識別子
//   - newJTI: 新しい jti
//
// 戻り値:
//   - error: 失敗の内容
func (r *accountRepository) UpdateJTI(ctx context.Context, accountID uint, newJTI string) error {
	return r.update(ctx, accountID, map[string]any{"jti": newJTI}, "jtiの更新に失敗しました")
}

// SaveResetToken は、リセットトークンのダイジェストと発行日時を保存します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - accountID: アカウントの識別子
//   - tokenDigest: トークンのダイジェスト
//   - issuedAt: 発行日時
//
// 戻り値:
//   - error: 失敗の内容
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

// UpdatePasswordAndConsumeResetToken は、パスワードの更新とリセットトークンの消費を1回のUPDATEで行います。
//
// 概要:
// パスワードハッシュの更新・リセットトークンのクリア・招待状態の反映を行います。
// 条件に tokenDigest を含めるため、同じトークンで同時に2回呼ばれても、先に更新した側がトークンを
// クリアし、後の側は条件に一致せず0行になります。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - accountID: アカウントの識別子
//   - tokenDigest: トークンのダイジェスト
//   - newPasswordHash: 新しいハッシュ
//   - passwordResetRequired: 更新後の招待状態
//
// 戻り値:
//   - bool: 更新した行が無ければ偽
//   - error: 失敗の内容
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
