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
)

// TokenIssuer はアクセストークン（JWT）を発行します。ロールは claim に含めません。
type TokenIssuer interface {
	// Issue は、アクセストークンを発行します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - accountID: アカウントの識別子
	//   - jti: トークンの識別子
	//
	// 戻り値:
	//   - string: アクセストークン
	//   - time.Time: 有効期限
	//   - error: 失敗の内容
	Issue(
		ctx context.Context,
		accountID uint,
		jti string,
	) (token string, expiresAt time.Time, err error)
}

// LoginUseCase はメールアドレスとパスワードで認証し、アクセストークンを発行します。
// 読み取りのみで、トランザクションは使いません。
type LoginUseCase struct {
	accounts    repository.AccountRepository
	roles       repository.UserRoleRepository
	credentials *service.CredentialVerificationService
	tokens      TokenIssuer
	assembler   *UserDetailAssembler
}

// NewLoginUseCase は LoginUseCase を返します。
func NewLoginUseCase(
	accounts repository.AccountRepository,
	roles repository.UserRoleRepository,
	credentials *service.CredentialVerificationService,
	tokens TokenIssuer,
	assembler *UserDetailAssembler,
) *LoginUseCase {
	return &LoginUseCase{
		accounts:    accounts,
		roles:       roles,
		credentials: credentials,
		tokens:      tokens,
		assembler:   assembler,
	}
}

// Execute は、ログインを実行します。
//
// 概要:
// 失敗の理由は区別せず、ユーザー列挙を防ぎます。
// ログインでは jti を更新しません（別の端末のセッションを失効させないため）。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - query: メールアドレスとパスワード
//
// 戻り値:
//   - dto.LoginResult: トークンとユーザー情報
//   - error: 失敗の内容
//
// エラー:
//   - UnauthorizedError（401）: 入力の不正、アカウントが無い（退会済みを含む）、パスワードの不一致、guardian ロール
func (u *LoginUseCase) Execute(ctx context.Context, query dto.LoginQuery) (dto.LoginResult, error) {
	result, err := u.login(ctx, query)
	if errors.Is(err, domainerrors.ErrInvalidCredentials) {
		return dto.LoginResult{}, NewUnauthorizedError(domainerrors.ErrInvalidCredentials.Error())
	}

	return result, err
}

func (u *LoginUseCase) login(ctx context.Context, query dto.LoginQuery) (dto.LoginResult, error) {
	email, err := valueobject.NewEmail(query.Email)
	if err != nil {
		return dto.LoginResult{}, domainerrors.ErrInvalidCredentials
	}

	raw, err := valueobject.NewRawPassword(query.Password)
	if err != nil {
		return dto.LoginResult{}, domainerrors.ErrInvalidCredentials
	}

	account, err := u.accounts.FindByEmail(ctx, email)
	if errors.Is(err, domainerrors.ErrAccountNotFound) {
		return dto.LoginResult{}, domainerrors.ErrInvalidCredentials
	}
	if err != nil {
		return dto.LoginResult{}, fmt.Errorf("アカウントの検索に失敗しました: %w", err)
	}

	if err = u.credentials.Verify(account, raw); err != nil {
		return dto.LoginResult{}, err
	}

	roleName, found, err := u.roles.FindByID(ctx, account.UserRoleID)
	if err != nil {
		return dto.LoginResult{}, fmt.Errorf("ロールの取得に失敗しました: %w", err)
	}
	if !found {
		return dto.LoginResult{}, domainerrors.ErrInvalidCredentials
	}

	token, expiresAt, err := u.tokens.Issue(ctx, account.ID, account.JTI)
	if err != nil {
		return dto.LoginResult{}, fmt.Errorf("アクセストークンの発行に失敗しました: %w", err)
	}

	detail, err := u.assembler.Assemble(ctx, account, roleName)
	if err != nil {
		return dto.LoginResult{}, err
	}

	return dto.LoginResult{User: detail, Token: token, ExpiresAt: expiresAt}, nil
}
