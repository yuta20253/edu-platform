package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
)

// ResetTokenGenerator は、パスワードリセットトークンの生の値を生成します。
type ResetTokenGenerator interface {
	Generate() (string, error)
}

// IssuePasswordSetupTokenUseCase は、招待メールに載せるパスワード設定トークンを発行します。
// メールの送信は呼び出し側が行います。
type IssuePasswordSetupTokenUseCase struct {
	accounts repository.AccountRepository
	tokens   ResetTokenGenerator
	digester service.ResetTokenDigester
	tx       transaction.TransactionManager
}

// NewIssuePasswordSetupTokenUseCase は IssuePasswordSetupTokenUseCase を返します。
func NewIssuePasswordSetupTokenUseCase(
	accounts repository.AccountRepository,
	tokens ResetTokenGenerator,
	digester service.ResetTokenDigester,
	tx transaction.TransactionManager,
) *IssuePasswordSetupTokenUseCase {
	return &IssuePasswordSetupTokenUseCase{
		accounts: accounts, tokens: tokens, digester: digester, tx: tx,
	}
}

// Execute はトークンを発行し、生の値を返します。
// ctx に呼び出し側のトランザクションがあれば、それに参加します。
// アカウントが無い（退会済みを含む）場合は ErrAccountNotFound を含むエラーを返します。
func (u *IssuePasswordSetupTokenUseCase) Execute(
	ctx context.Context,
	cmd dto.IssuePasswordSetupTokenCommand,
) (dto.IssuePasswordSetupTokenResult, error) {
	account, err := u.accounts.FindByID(ctx, cmd.AccountID)
	if err != nil {
		return dto.IssuePasswordSetupTokenResult{},
			fmt.Errorf("アカウントの検索に失敗しました: %w", err)
	}

	rawToken, err := u.tokens.Generate()
	if err != nil {
		return dto.IssuePasswordSetupTokenResult{},
			fmt.Errorf("トークンの生成に失敗しました: %w", err)
	}

	digest := u.digester.Digest(rawToken)

	err = u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		return u.accounts.SaveResetToken(ctx, account.ID, digest, time.Now())
	})
	if err != nil {
		return dto.IssuePasswordSetupTokenResult{},
			fmt.Errorf("トークンの保存に失敗しました: %w", err)
	}

	return dto.IssuePasswordSetupTokenResult{RawToken: rawToken}, nil
}
