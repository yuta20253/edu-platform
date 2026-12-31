package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
)

const passwordUpdatedMessage = "パスワードを更新しました。"

// ChangePasswordUseCase は、リセットトークンを消費してパスワードを更新します。
// 招待メールのリンクからの初回設定もこのUseCaseで行い、招待待ちを解消します。
type ChangePasswordUseCase struct {
	accounts   repository.AccountRepository
	roles      repository.UserRoleRepository
	lifecycle  *service.PasswordResetLifecyclePolicy
	digester   service.ResetTokenDigester
	period     valueobject.ResetTokenValidityPeriod
	hasher     service.PasswordHasher
	tx         transaction.TransactionManager
	attributes repository.PasswordUpdateAttributesRepository
	validation *service.PasswordUpdateValidationPolicy
}

// NewChangePasswordUseCase は ChangePasswordUseCase を返します。
func NewChangePasswordUseCase(
	accounts repository.AccountRepository,
	roles repository.UserRoleRepository,
	lifecycle *service.PasswordResetLifecyclePolicy,
	digester service.ResetTokenDigester,
	period valueobject.ResetTokenValidityPeriod,
	hasher service.PasswordHasher,
	tx transaction.TransactionManager,
	attributes repository.PasswordUpdateAttributesRepository,
	validation *service.PasswordUpdateValidationPolicy,
) *ChangePasswordUseCase {
	return &ChangePasswordUseCase{
		accounts: accounts, roles: roles, lifecycle: lifecycle, digester: digester, period: period,
		hasher: hasher, tx: tx, attributes: attributes, validation: validation,
	}
}

// newPasswordInput は、検証した新しいパスワードです。
type newPasswordInput struct {
	// hash は、文字数の違反がある場合は空です。
	hash string
	// lengthErr は、文字数の違反です。トークンと属性の検証の後にまとめて返します。
	lengthErr error
}

// Execute は、パスワードを更新します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cmd: リセットトークンと新しいパスワード
//
// 戻り値:
//   - dto.ChangePasswordResult: 更新の結果
//   - error: 失敗の内容
//
// エラー:
//   - 422: トークンが無効か期限切れ、またはパスワードや属性の違反
func (u *ChangePasswordUseCase) Execute(
	ctx context.Context,
	cmd dto.ChangePasswordCommand,
) (dto.ChangePasswordResult, error) {
	if err := u.change(ctx, cmd); err != nil {
		return dto.ChangePasswordResult{}, toPasswordResetError(err)
	}

	return dto.ChangePasswordResult{Message: passwordUpdatedMessage}, nil
}

func (u *ChangePasswordUseCase) change(ctx context.Context, cmd dto.ChangePasswordCommand) error {
	// ハッシュ化は検索結果に依存しないため、DB接続を握るトランザクションの外で行う
	input, err := u.preparePassword(cmd)
	if err != nil {
		return err
	}

	return u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		return u.consume(ctx, u.digester.Digest(cmd.ResetPasswordToken), input)
	})
}

// preparePassword は、確認用パスワードの一致と文字数を検証し、違反が無ければハッシュ化します。
//
// 引数:
//   - cmd: 新しいパスワードと確認用パスワード
//
// 戻り値:
//   - newPasswordInput: ハッシュか、文字数の違反
//   - error: 失敗の内容
//
// エラー:
//   - ErrPasswordConfirmationMismatch: 確認用パスワードが一致しない
func (u *ChangePasswordUseCase) preparePassword(
	cmd dto.ChangePasswordCommand,
) (newPasswordInput, error) {
	password, err := valueobject.NewRawPassword(cmd.Password)
	if err != nil {
		if cmd.PasswordConfirmation != "" {
			return newPasswordInput{}, domainerrors.ErrPasswordConfirmationMismatch
		}

		// 確認用も含めて未入力の場合は、文字数が足りないものとして扱う
		return newPasswordInput{lengthErr: domainerrors.ErrPasswordTooShort}, nil
	}

	// 確認用パスワードが未入力のときも、パスワードと一致しないものとして扱う
	confirmation, err := valueobject.NewRawPassword(cmd.PasswordConfirmation)
	if err != nil || !password.Matches(confirmation) {
		return newPasswordInput{}, domainerrors.ErrPasswordConfirmationMismatch
	}

	if err = password.ValidateLength(); err != nil {
		return newPasswordInput{lengthErr: err}, nil
	}

	hash, err := u.hasher.Hash(password.Reveal())
	if err != nil {
		return newPasswordInput{}, fmt.Errorf("パスワードのハッシュ化に失敗しました: %w", err)
	}

	return newPasswordInput{hash: hash}, nil
}

// consume は、トークンと属性を検証してパスワードを更新します。
//
// 概要:
// トランザクション内で呼びます。
//
// 引数:
//   - ctx: トランザクションを持つコンテキスト
//   - tokenDigest: リセットトークンのダイジェスト
//   - input: ハッシュか、文字数の違反
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrResetTokenNotFound: トークンに該当が無いか、先に消費された
//   - ErrResetTokenNotIssued: トークンが未発行
//   - ErrResetTokenExpired: トークンが期限切れ
//   - *passwordResetValidationError: 属性か文字数の違反
//   - ErrInvalidRole: 招待の解消の対象外のロール
func (u *ChangePasswordUseCase) consume(
	ctx context.Context,
	tokenDigest string,
	input newPasswordInput,
) error {
	account, err := u.findConsumableAccount(ctx, tokenDigest)
	if err != nil {
		return err
	}

	if err = u.validateAccount(ctx, account.ID, input.lengthErr); err != nil {
		return err
	}

	if err = u.completeInvitation(ctx, account); err != nil {
		return err
	}

	consumed, err := u.accounts.UpdatePasswordAndConsumeResetToken(
		ctx, account.ID, tokenDigest, input.hash, account.PasswordResetRequired,
	)
	if err != nil {
		return fmt.Errorf("パスワードの更新に失敗しました: %w", err)
	}

	// 同じトークンが先に消費された場合
	if !consumed {
		return domainerrors.ErrResetTokenNotFound
	}

	return nil
}

// findConsumableAccount は、有効なトークンを持つアカウントを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - tokenDigest: リセットトークンのダイジェスト
//
// 戻り値:
//   - *entity.Account: アカウント
//   - error: 失敗の内容
//
// エラー:
//   - ErrResetTokenNotFound: トークンに該当が無い
//   - ErrResetTokenNotIssued: トークンが未発行
//   - ErrResetTokenExpired: トークンが期限切れ
func (u *ChangePasswordUseCase) findConsumableAccount(
	ctx context.Context,
	tokenDigest string,
) (*entity.Account, error) {
	account, err := u.accounts.FindByResetToken(ctx, tokenDigest)
	if errors.Is(err, domainerrors.ErrAccountNotFound) {
		return nil, domainerrors.ErrResetTokenNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("アカウントの検索に失敗しました: %w", err)
	}

	if err = u.lifecycle.CanConsume(account.ResetToken, time.Now(), u.period); err != nil {
		return nil, err
	}

	return account, nil
}

// validateAccount は、属性の違反と文字数の違反を、この順にまとめて返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - accountID: アカウントの識別子
//   - lengthErr: 文字数の違反。無ければ nil
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - *passwordResetValidationError: 違反がある
func (u *ChangePasswordUseCase) validateAccount(
	ctx context.Context,
	accountID uint,
	lengthErr error,
) error {
	attrs, err := u.attributes.FindPasswordUpdateAttributes(ctx, accountID)
	if err != nil {
		return fmt.Errorf("属性の取得に失敗しました: %w", err)
	}

	violations := u.validation.Validate(attrs)
	if lengthErr != nil {
		violations = append(violations, lengthErr)
	}

	if len(violations) > 0 {
		return newPasswordResetError(violations...)
	}

	return nil
}

// completeInvitation は、招待待ちを解消します。
//
// 概要:
// 対象外のロール（guardian）は変更しません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - account: 対象のアカウント
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrInvalidRole: 招待の解消の対象外のロール
func (u *ChangePasswordUseCase) completeInvitation(
	ctx context.Context,
	account *entity.Account,
) error {
	roleName, found, err := u.roles.FindByID(ctx, account.UserRoleID)
	if err != nil {
		return fmt.Errorf("ロールの取得に失敗しました: %w", err)
	}
	if !found {
		return nil
	}

	return account.CompleteInvitation(roleName)
}
