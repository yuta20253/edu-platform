// Package authentication は、ログイン・ログアウト・新規登録・パスワードリセットと、
// アクセストークンの検証を担う authentication Context です。
package authentication

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/profile"
	"github.com/yuta20253/edu-platform/go/internal/shared/config"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

// 他Contextと cmd/server が使う型です。application の型を再公開します。
type (
	// TeacherPermissionReader は、教員の権限設定を参照します。
	TeacherPermissionReader = application.TeacherPermissionReader
	// TeacherPermissionSummary は、教員の権限設定です。
	TeacherPermissionSummary = application.TeacherPermissionSummary
	// ProfileSummary は、氏名・個人情報・住所の参照結果です。
	ProfileSummary = application.ProfileSummary
	// AddressView は、住所の参照結果です。
	AddressView = application.AddressView
	// HighSchoolSummary は、高校の参照結果です。
	HighSchoolSummary = application.HighSchoolSummary
	// GradeSummary は、学年の参照結果です。
	GradeSummary = application.GradeSummary
	// UserDetail は、ログイン・GET /api/v1/me が返すユーザー情報一式です。
	UserDetail = dto.UserDetail
)

const (
	productionEnv = "production"
	// resetTokenLifetime は、パスワードリセットトークンの有効期間です。
	resetTokenLifetime = 6 * time.Hour
)

// Context は、authentication Context の依存関係と公開操作を持ちます。
type Context struct {
	handlers           presentation.Handlers
	verifyAccessToken  *usecase.VerifyAccessTokenUseCase
	issuePasswordSetup *usecase.IssuePasswordSetupTokenUseCase
	getCurrentUser     *usecase.GetCurrentUserUseCase
}

// NewContext は、authentication Context を組み立てます。
// cfg の鍵が空でないことは、呼び出し元が起動時に検証します。
// メールは何も送らない Sender に委ねます（実送信は行いません）。
func NewContext(
	db *gorm.DB,
	cfg *config.Config,
	logger *slog.Logger,
	profileContext *profile.Context,
	masterDataContext *masterdata.Context,
	teacherPermissionReader TeacherPermissionReader,
) (*Context, error) {
	p, err := newParts(
		db, cfg, logger, profileContext, masterDataContext, teacherPermissionReader,
	)
	if err != nil {
		return nil, fmt.Errorf("authenticationの組み立てに失敗しました: %w", err)
	}

	return newContext(db, cfg, logger, p), nil
}

// newContext は、部品から UseCase と Handler を組み立てます。
func newContext(db *gorm.DB, cfg *config.Config, logger *slog.Logger, p parts) *Context {
	accounts, roles := p.repos.accounts, p.repos.roles
	c := &Context{
		verifyAccessToken: usecase.NewVerifyAccessTokenUseCase(
			accounts, roles, security.NewJWTTokenVerifier(cfg.JWTSecretKey),
		),
		issuePasswordSetup: usecase.NewIssuePasswordSetupTokenUseCase(
			accounts, p.creds.tokens, p.creds.digester, p.tx,
		),
		getCurrentUser: usecase.NewGetCurrentUserUseCase(accounts, roles, p.assembler),
	}

	c.handlers = presentation.Handlers{
		Session:      newSessionHandler(cfg, p),
		CurrentUser:  handler.NewCurrentUserHandler(c.getCurrentUser),
		Registration: newRegistrationHandler(p),
		PasswordReset: newPasswordResetHandler(
			p, gormrepo.NewPasswordUpdateAttributesRepository(db), logger,
		),
	}

	return c
}

// RegisterRoutes は、全エンドポイントを登録します。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証ミドルウェア
func (c *Context) RegisterRoutes(rg *gin.RouterGroup, auth gin.HandlerFunc) {
	presentation.RegisterRoutes(rg, auth, c.handlers)
}

// VerifyAccessToken は、アクセストークンを検証します。
//
// 概要:
// 認証ミドルウェアに渡します。err が非nilなら検証の途中の技術的な障害です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - token: アクセストークン
//
// 戻り値:
//   - currentuser.User: current user
//   - bool: 偽なら無効なトークン
//   - error: 失敗の内容
func (c *Context) VerifyAccessToken(
	ctx context.Context,
	token string,
) (currentuser.User, bool, error) {
	result, err := c.verifyAccessToken.Execute(ctx, dto.VerifyAccessTokenQuery{Token: token})
	if err != nil || !result.Valid {
		return currentuser.User{}, false, err
	}

	return currentuser.User{AccountID: result.AccountID, Role: result.RoleName}, true, nil
}

// IssuePasswordSetupToken は、招待メールに載せるパスワード設定トークンを発行し、生の値を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - accountID: アカウントの識別子
//
// 戻り値:
//   - string: トークンの生の値
//   - error: 失敗の内容
//
// エラー:
//   - ErrAccountNotFound を含むエラー: アカウントが無い（退会済みを含む）
func (c *Context) IssuePasswordSetupToken(
	ctx context.Context,
	accountID uint,
) (rawToken string, err error) {
	result, err := c.issuePasswordSetup.Execute(
		ctx, dto.IssuePasswordSetupTokenCommand{AccountID: accountID},
	)
	if err != nil {
		return "", err
	}

	return result.RawToken, nil
}

// GetCurrentUser は、指定したアカウントのユーザー情報一式を返します。
//
// 概要:
// 認可は行いません。呼び出し元が認証済みのアカウントの accountID を渡します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - accountID: アカウントの識別子
//
// 戻り値:
//   - UserDetail: ユーザー情報一式
//   - error: 失敗の内容
//
// エラー:
//   - UnauthorizedError（401）: アカウントが存在しない（退会済みを含む）か、guardian ロール
func (c *Context) GetCurrentUser(ctx context.Context, accountID uint) (UserDetail, error) {
	result, err := c.getCurrentUser.Execute(ctx, dto.GetCurrentUserQuery{AccountID: accountID})
	if err != nil {
		return UserDetail{}, err
	}

	return result.User, nil
}
