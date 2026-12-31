package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// リセットトークンの検証の応答の文言です。
const (
	validResetTokenMessage   = "トークンは有効です。"
	expiredResetTokenMessage = "トークンの有効期限が切れています。"
	resetUserNotFoundMessage = "ユーザーが見つかりません。"
)

// VerifyResetTokenUseCase は、リセットトークンが有効かを確認します。
// 読み取りのみで、トランザクションは使いません。
type VerifyResetTokenUseCase struct {
	accounts repository.AccountRepository
	policy   *service.PasswordResetLifecyclePolicy
	digester service.ResetTokenDigester
	period   valueobject.ResetTokenValidityPeriod
}

// NewVerifyResetTokenUseCase は VerifyResetTokenUseCase を返します。
func NewVerifyResetTokenUseCase(
	accounts repository.AccountRepository,
	policy *service.PasswordResetLifecyclePolicy,
	digester service.ResetTokenDigester,
	period valueobject.ResetTokenValidityPeriod,
) *VerifyResetTokenUseCase {
	return &VerifyResetTokenUseCase{
		accounts: accounts, policy: policy, digester: digester, period: period,
	}
}

// Execute は、リセットトークンを検証します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - query: 検証するトークン
//
// 戻り値:
//   - dto.VerifyResetTokenResult: 検証の結果
//   - error: 失敗の内容
//
// エラー:
//   - 404: 該当するアカウントが無い
//   - 401: 期限切れ（発行日時が無い場合を含む）
func (u *VerifyResetTokenUseCase) Execute(
	ctx context.Context,
	query dto.VerifyResetTokenQuery,
) (dto.VerifyResetTokenResult, error) {
	account, err := u.accounts.FindByResetToken(ctx, u.digester.Digest(query.ResetPasswordToken))
	if errors.Is(err, domainerrors.ErrAccountNotFound) {
		return dto.VerifyResetTokenResult{}, apperror.NewNotFound(resetUserNotFoundMessage)
	}
	if err != nil {
		return dto.VerifyResetTokenResult{}, fmt.Errorf("アカウントの検索に失敗しました: %w", err)
	}

	err = u.policy.CanConsume(account.ResetToken, time.Now(), u.period)
	if errors.Is(err, domainerrors.ErrResetTokenExpired) ||
		errors.Is(err, domainerrors.ErrResetTokenNotIssued) {
		return dto.VerifyResetTokenResult{}, NewUnauthorizedError(expiredResetTokenMessage)
	}
	if err != nil {
		return dto.VerifyResetTokenResult{}, err
	}

	return dto.VerifyResetTokenResult{Message: validResetTokenMessage}, nil
}
