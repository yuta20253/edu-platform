package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
)

const passwordResetRequestedMessage = "パスワード変更メールを送信しました。"

// PasswordResetNotifier は、パスワードリセットメールの送信を依頼します。
// 送信の失敗は実装が記録し、呼び出し側へはエラーを返しません（依頼の結果から、アカウントの有無を
// 推測させないため）。UseCase は戻り値を使いません。
type PasswordResetNotifier interface {
	// NotifyPasswordResetRequested は、パスワード再設定の案内を通知します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - mail: 通知の内容
	//
	// 戻り値:
	//   - error: 失敗の内容
	NotifyPasswordResetRequested(ctx context.Context, mail PasswordResetMail) error
}

// PasswordResetMail はパスワードリセットメールに載せる内容です。
type PasswordResetMail struct {
	AccountID uint
	Email     string
	// Token はメールに載せる生のトークンで、DBには保存しません。
	Token    string
	IssuedAt time.Time
}

// RequestPasswordResetUseCase は、リセットトークンを発行してメールの送信を依頼します。
type RequestPasswordResetUseCase struct {
	accounts repository.AccountRepository
	tokens   ResetTokenGenerator
	digester service.ResetTokenDigester
	tx       transaction.TransactionManager
	notifier PasswordResetNotifier
	logger   *slog.Logger
}

// NewRequestPasswordResetUseCase は RequestPasswordResetUseCase を返します。
func NewRequestPasswordResetUseCase(
	accounts repository.AccountRepository,
	tokens ResetTokenGenerator,
	digester service.ResetTokenDigester,
	tx transaction.TransactionManager,
	notifier PasswordResetNotifier,
	logger *slog.Logger,
) *RequestPasswordResetUseCase {
	// 通知先が無いと、存在するアドレスの依頼だけが nil 参照で失敗するため、配線の誤りは起動時に検出する
	if notifier == nil {
		panic("usecase: NewRequestPasswordResetUseCase の notifier が nil です")
	}

	return &RequestPasswordResetUseCase{
		accounts: accounts, tokens: tokens, digester: digester, tx: tx,
		notifier: notifier, logger: logger,
	}
}

// Execute は、パスワード再設定の依頼を受け付けます。
//
// 概要:
// アカウントの有無が分からないよう、内部の失敗も含めて常に同じ成功の結果を返し、
// エラーは返しません。内部の失敗は記録します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cmd: 依頼の入力
//
// 戻り値:
//   - dto.RequestPasswordResetResult: 受け付けの結果
//   - error: 常に nil
func (u *RequestPasswordResetUseCase) Execute(
	ctx context.Context,
	cmd dto.RequestPasswordResetCommand,
) (dto.RequestPasswordResetResult, error) {
	if err := u.request(ctx, cmd); err != nil {
		u.logger.ErrorContext(ctx, "パスワード再設定の依頼の処理に失敗しました", "error", err)
	}

	return dto.RequestPasswordResetResult{Message: passwordResetRequestedMessage}, nil
}

func (u *RequestPasswordResetUseCase) request(
	ctx context.Context,
	cmd dto.RequestPasswordResetCommand,
) error {
	email, err := valueobject.NewEmail(cmd.Email)
	if err != nil {
		// 形式の不正なアドレスのアカウントは無いため、検索せずに終える
		return nil
	}

	account, err := u.accounts.FindByEmail(ctx, email)
	if errors.Is(err, domainerrors.ErrAccountNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("アカウントの検索に失敗しました: %w", err)
	}

	rawToken, err := u.tokens.Generate()
	if err != nil {
		return fmt.Errorf("トークンの生成に失敗しました: %w", err)
	}

	digest, issuedAt := u.digester.Digest(rawToken), time.Now()

	err = u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		return u.accounts.SaveResetToken(ctx, account.ID, digest, issuedAt)
	})
	if err != nil {
		return fmt.Errorf("トークンの保存に失敗しました: %w", err)
	}

	// 送信の失敗の記録は PasswordResetNotifier の実装の責務のため、戻り値は捨てる
	_ = u.notifier.NotifyPasswordResetRequested(ctx, PasswordResetMail{
		AccountID: account.ID, Email: account.Email.String(), Token: rawToken, IssuedAt: issuedAt,
	})

	return nil
}
