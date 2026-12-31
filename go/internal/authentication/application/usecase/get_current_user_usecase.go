package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
)

const unauthenticatedMessage = "ログインしてください"

// GetCurrentUserUseCase は、認証済みのアカウント自身のユーザー情報一式を返します。
// 読み取りのみで、トランザクションは使いません。
type GetCurrentUserUseCase struct {
	accounts  repository.AccountRepository
	roles     repository.UserRoleRepository
	assembler *UserDetailAssembler
}

// NewGetCurrentUserUseCase は GetCurrentUserUseCase を返します。
func NewGetCurrentUserUseCase(
	accounts repository.AccountRepository,
	roles repository.UserRoleRepository,
	assembler *UserDetailAssembler,
) *GetCurrentUserUseCase {
	return &GetCurrentUserUseCase{accounts: accounts, roles: roles, assembler: assembler}
}

// Execute は、query.AccountID のユーザー情報を返します。
//
// 概要:
// 認証の時点で拒否されているため、エラーの 401 には通常は到達しません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - query: 対象のアカウント
//
// 戻り値:
//   - dto.GetCurrentUserResult: ユーザー情報
//   - error: 失敗の内容
//
// エラー:
//   - UnauthorizedError（401）: アカウントが存在しない（退会済みを含む）か、guardian ロール
func (u *GetCurrentUserUseCase) Execute(
	ctx context.Context,
	query dto.GetCurrentUserQuery,
) (dto.GetCurrentUserResult, error) {
	result, err := u.getCurrentUser(ctx, query)
	if errors.Is(err, domainerrors.ErrAccountNotFound) {
		return dto.GetCurrentUserResult{}, NewUnauthorizedError(unauthenticatedMessage)
	}

	return result, err
}

func (u *GetCurrentUserUseCase) getCurrentUser(
	ctx context.Context,
	query dto.GetCurrentUserQuery,
) (dto.GetCurrentUserResult, error) {
	account, err := u.accounts.FindByID(ctx, query.AccountID)
	if err != nil {
		return dto.GetCurrentUserResult{}, err
	}

	roleName, found, err := u.roles.FindByID(ctx, account.UserRoleID)
	if err != nil {
		return dto.GetCurrentUserResult{}, fmt.Errorf("ロールの取得に失敗しました: %w", err)
	}
	if !found {
		return dto.GetCurrentUserResult{}, domainerrors.ErrAccountNotFound
	}

	detail, err := u.assembler.Assemble(ctx, account, roleName)
	if err != nil {
		return dto.GetCurrentUserResult{}, err
	}

	return dto.GetCurrentUserResult{User: detail}, nil
}
