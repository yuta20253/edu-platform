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
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/mail"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/profile"
	"github.com/yuta20253/edu-platform/go/internal/shared/config"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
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

// parts は、複数のUseCaseが使う部品です。
type parts struct {
	repositories
	directories
	credentialParts
	assembler *usecase.UserDetailAssembler
	tx        transaction.TransactionManager
	notifier  *mail.AuthNotifier
}

// repositories は、永続化の部品です。
type repositories struct {
	accounts repository.AccountRepository
	roles    repository.UserRoleRepository
}

// directories は、master-data を参照する部品です。
type directories struct {
	highSchools application.HighSchoolDirectory
	grades      application.GradeDirectory
}

// credentialParts は、パスワードとリセットトークンを扱う部品です。
type credentialParts struct {
	hasher   service.PasswordHasher
	tokens   *security.SecureTokenGenerator
	digester service.ResetTokenDigester
	period   valueobject.ResetTokenValidityPeriod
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
	digester, err := security.NewDeviseResetTokenDigester(cfg.SecretKeyBase)
	if err != nil {
		return nil, fmt.Errorf("authenticationの組み立てに失敗しました: %w", err)
	}

	period, err := valueobject.NewResetTokenValidityPeriod(resetTokenLifetime)
	if err != nil {
		return nil, fmt.Errorf("authenticationの組み立てに失敗しました: %w", err)
	}

	repos := repositories{
		accounts: gormrepo.NewAccountRepository(db),
		roles:    gormrepo.NewUserRoleRepository(db),
	}
	dirs := directories{
		highSchools: contextadapter.NewHighSchoolDirectory(masterDataContext),
		grades:      contextadapter.NewGradeDirectory(masterDataContext),
	}
	p := parts{
		repositories: repos,
		directories:  dirs,
		credentialParts: credentialParts{
			hasher:   security.NewBcryptPasswordHasher(),
			tokens:   security.NewSecureTokenGenerator(),
			digester: digester,
			period:   period,
		},
		assembler: usecase.NewUserDetailAssembler(
			dirs.highSchools, dirs.grades, contextadapter.NewProfileReader(profileContext),
			teacherPermissionReader,
		),
		tx:       gormtx.NewTransactionManager(db),
		notifier: mail.NewAuthNotifier(cfg.FrontendURL, mail.NopSender{}, logger),
	}

	return newContext(db, cfg, logger, p), nil
}

// newContext は、部品から UseCase と Handler を組み立てます。
func newContext(db *gorm.DB, cfg *config.Config, logger *slog.Logger, p parts) *Context {
	c := &Context{
		verifyAccessToken: usecase.NewVerifyAccessTokenUseCase(
			p.accounts, p.roles, security.NewJWTTokenVerifier(cfg.JWTSecretKey),
		),
		issuePasswordSetup: usecase.NewIssuePasswordSetupTokenUseCase(
			p.accounts, p.tokens, p.digester, p.tx,
		),
		getCurrentUser: usecase.NewGetCurrentUserUseCase(p.accounts, p.roles, p.assembler),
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

// newSessionHandler は、ログイン・ログアウトのHandlerを組み立てます。
// アクセストークンの Cookie の Secure は、APP_ENV が production のときだけ付けます。
func newSessionHandler(cfg *config.Config, p parts) *handler.SessionHandler {
	login := usecase.NewLoginUseCase(
		p.accounts, p.roles, service.NewCredentialVerificationService(p.hasher),
		security.NewJWTTokenIssuer(cfg.JWTSecretKey), p.assembler,
	)
	logout := usecase.NewLogoutUseCase(p.accounts, p.tokens, p.tx)

	return handler.NewSessionHandler(login, logout, cfg.AppEnv == productionEnv)
}

func newRegistrationHandler(p parts) *handler.RegistrationHandler {
	return handler.NewRegistrationHandler(usecase.NewRegisterUseCase(
		p.roles, p.highSchools, p.grades, p.accounts,
		&service.RegistrationEligibilityPolicy{}, &service.ProvisionalAccountActivationPolicy{},
		p.hasher, p.tx, p.assembler, p.notifier,
	))
}

func newPasswordResetHandler(
	p parts,
	attributes repository.PasswordUpdateAttributesRepository,
	logger *slog.Logger,
) *handler.PasswordResetHandler {
	lifecycle := &service.PasswordResetLifecyclePolicy{}

	return handler.NewPasswordResetHandler(
		usecase.NewRequestPasswordResetUseCase(
			p.accounts, p.tokens, p.digester, p.tx, p.notifier, logger,
		),
		usecase.NewChangePasswordUseCase(
			p.accounts, p.roles, lifecycle, p.digester, p.period, p.hasher, p.tx,
			attributes, &service.PasswordUpdateValidationPolicy{},
		),
		usecase.NewVerifyResetTokenUseCase(p.accounts, lifecycle, p.digester, p.period),
	)
}

// RegisterRoutes は、全エンドポイントを rg（/api/v1のグループ）へ登録します。
// auth は、認証ミドルウェアです。
func (c *Context) RegisterRoutes(rg *gin.RouterGroup, auth gin.HandlerFunc) {
	presentation.RegisterRoutes(rg, auth, c.handlers)
}

// VerifyAccessToken は、アクセストークンを検証します。認証ミドルウェアに渡します。
// ok が偽なら無効なトークン、err が非nilなら検証の途中の技術的な障害です。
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
// 認可は行いません。呼び出し元が認証済みのアカウントの accountID を渡します。
func (c *Context) GetCurrentUser(ctx context.Context, accountID uint) (UserDetail, error) {
	result, err := c.getCurrentUser.Execute(ctx, dto.GetCurrentUserQuery{AccountID: accountID})
	if err != nil {
		return UserDetail{}, err
	}

	return result.User, nil
}
