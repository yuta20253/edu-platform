package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
)

// TokenClaims は、検証に成功したアクセストークンが持つ claim のうち、認証に使うものです。
type TokenClaims struct {
	AccountID uint
	JTI       string
}

// TokenVerifier はアクセストークン（JWT）を検証します。
// 署名・有効期限・scp が不正なときは ok が false です。
type TokenVerifier interface {
	// Verify は、アクセストークンを検証します。
	//
	// 引数:
	//   - token: アクセストークン
	//
	// 戻り値:
	//   - TokenClaims: トークンの内容
	//   - bool: 有効なら真
	Verify(token string) (claims TokenClaims, ok bool)
}

// VerifyAccessTokenUseCase はアクセストークンが有効か（署名・有効期限・アカウントの存在・jti・ロール）を判定します。
// 読み取りのみで、トランザクションは使いません。
type VerifyAccessTokenUseCase struct {
	accounts repository.AccountRepository
	roles    repository.UserRoleRepository
	verifier TokenVerifier
}

// NewVerifyAccessTokenUseCase は VerifyAccessTokenUseCase を返します。
func NewVerifyAccessTokenUseCase(
	accounts repository.AccountRepository,
	roles repository.UserRoleRepository,
	verifier TokenVerifier,
) *VerifyAccessTokenUseCase {
	return &VerifyAccessTokenUseCase{accounts: accounts, roles: roles, verifier: verifier}
}

// Execute は、トークンを検証します。
//
// 概要:
// 無効なトークンはエラーにせず Valid を false にして返します。
// DB障害などの技術的な失敗は、エラーとして返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - query: 検証するトークン
//
// 戻り値:
//   - dto.VerifyAccessTokenResult: 検証の結果
//   - error: 失敗の内容
func (u *VerifyAccessTokenUseCase) Execute(
	ctx context.Context,
	query dto.VerifyAccessTokenQuery,
) (dto.VerifyAccessTokenResult, error) {
	claims, ok := u.verifier.Verify(query.Token)
	if !ok {
		return dto.VerifyAccessTokenResult{}, nil
	}

	account, err := u.accounts.FindByID(ctx, claims.AccountID)
	if errors.Is(err, domainerrors.ErrAccountNotFound) {
		return dto.VerifyAccessTokenResult{}, nil
	}
	if err != nil {
		return dto.VerifyAccessTokenResult{}, fmt.Errorf("アカウントの検索に失敗しました: %w", err)
	}

	// ログアウトで jti が更新されると、以前発行したトークンの jti と一致しなくなる
	if account.JTI != claims.JTI {
		return dto.VerifyAccessTokenResult{}, nil
	}

	roleName, found, err := u.roles.FindByID(ctx, account.UserRoleID)
	if err != nil {
		return dto.VerifyAccessTokenResult{}, fmt.Errorf("ロールの取得に失敗しました: %w", err)
	}
	if !found {
		return dto.VerifyAccessTokenResult{}, nil
	}

	return dto.VerifyAccessTokenResult{Valid: true, AccountID: account.ID, RoleName: roleName}, nil
}
