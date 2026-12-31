package usecase

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
)

const logoutMessage = "ログアウトしました。"

// JTIGenerator はセッション識別子（jti）を生成します。
type JTIGenerator interface {
	// Generate は、新しい jti を生成します。
	//
	// 戻り値:
	//   - string: jti
	//   - error: 失敗の内容
	Generate() (string, error)
}

// LogoutUseCase は jti を更新し、発行済みのアクセストークンを失効させます。
type LogoutUseCase struct {
	accounts repository.AccountRepository
	jtis     JTIGenerator
	tx       transaction.TransactionManager
}

// NewLogoutUseCase は LogoutUseCase を返します。
func NewLogoutUseCase(
	accounts repository.AccountRepository,
	jtis JTIGenerator,
	tx transaction.TransactionManager,
) *LogoutUseCase {
	return &LogoutUseCase{accounts: accounts, jtis: jtis, tx: tx}
}

// Execute は、アカウントの jti を更新してログアウトします。
//
// 概要:
// 新しい jti を生成し、1つのトランザクションで更新します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cmd: 対象のアカウント
//
// 戻り値:
//   - dto.LogoutResult: ログアウトの結果
//   - error: 失敗の内容
func (u *LogoutUseCase) Execute(
	ctx context.Context,
	cmd dto.LogoutCommand,
) (dto.LogoutResult, error) {
	newJTI, err := u.jtis.Generate()
	if err != nil {
		return dto.LogoutResult{}, fmt.Errorf("jtiの生成に失敗しました: %w", err)
	}

	err = u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		return u.accounts.UpdateJTI(ctx, cmd.AccountID, newJTI)
	})
	if err != nil {
		return dto.LogoutResult{}, fmt.Errorf("jtiの更新に失敗しました: %w", err)
	}

	return dto.LogoutResult{Message: logoutMessage}, nil
}
