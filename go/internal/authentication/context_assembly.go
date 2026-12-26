package authentication

import (
	"log/slog"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/mail"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/profile"
	"github.com/yuta20253/edu-platform/go/internal/shared/config"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// parts は、複数のUseCaseが使う部品です。
type parts struct {
	repos     repositories
	dirs      directories
	creds     credentialParts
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

// newParts は、複数のUseCaseが使う部品を組み立てます。
func newParts(
	db *gorm.DB,
	cfg *config.Config,
	logger *slog.Logger,
	profileContext *profile.Context,
	masterDataContext *masterdata.Context,
	teacherPermissionReader TeacherPermissionReader,
) (parts, error) {
	digester, err := security.NewDeviseResetTokenDigester(cfg.SecretKeyBase)
	if err != nil {
		return parts{}, err
	}

	period, err := valueobject.NewResetTokenValidityPeriod(resetTokenLifetime)
	if err != nil {
		return parts{}, err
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
		repos: repos,
		dirs:  dirs,
		creds: credentialParts{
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

	return p, nil
}

// newSessionHandler は、ログイン・ログアウトのHandlerを組み立てます。
// アクセストークンの Cookie の Secure は、APP_ENV が production のときだけ付けます。
func newSessionHandler(cfg *config.Config, p parts) *handler.SessionHandler {
	accounts, tokens := p.repos.accounts, p.creds.tokens
	login := usecase.NewLoginUseCase(
		accounts, p.repos.roles, service.NewCredentialVerificationService(p.creds.hasher),
		security.NewJWTTokenIssuer(cfg.JWTSecretKey), p.assembler,
	)
	logout := usecase.NewLogoutUseCase(accounts, tokens, p.tx)

	return handler.NewSessionHandler(login, logout, cfg.AppEnv == productionEnv)
}

func newRegistrationHandler(p parts) *handler.RegistrationHandler {
	return handler.NewRegistrationHandler(usecase.NewRegisterUseCase(
		p.repos.roles, p.dirs.highSchools, p.dirs.grades, p.repos.accounts,
		&service.RegistrationEligibilityPolicy{}, &service.ProvisionalAccountActivationPolicy{},
		p.creds.hasher, p.tx, p.assembler, p.notifier,
	))
}

func newPasswordResetHandler(
	p parts,
	attributes repository.PasswordUpdateAttributesRepository,
	logger *slog.Logger,
) *handler.PasswordResetHandler {
	lifecycle := &service.PasswordResetLifecyclePolicy{}
	accounts, creds := p.repos.accounts, p.creds

	return handler.NewPasswordResetHandler(
		usecase.NewRequestPasswordResetUseCase(
			accounts, creds.tokens, creds.digester, p.tx, p.notifier, logger,
		),
		usecase.NewChangePasswordUseCase(
			accounts, p.repos.roles, lifecycle, creds.digester, creds.period, creds.hasher, p.tx,
			attributes, &service.PasswordUpdateValidationPolicy{},
		),
		usecase.NewVerifyResetTokenUseCase(accounts, lifecycle, creds.digester, creds.period),
	)
}
