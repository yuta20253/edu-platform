package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
)

// AccountActivationNotifier は、仮アカウントの有効化の完了を、元のメールアドレス宛に通知します。
type AccountActivationNotifier interface {
	// NotifyAccountActivated は、仮アカウントの有効化の完了を通知します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - mail: 通知の内容
	//
	// 戻り値:
	//   - error: 失敗の内容
	NotifyAccountActivated(ctx context.Context, mail AccountActivationMail) error
}

// AccountActivationMail は、有効化完了メールに載せる内容です。
type AccountActivationMail struct {
	AccountID uint
	// OriginalEmail は、仮アカウントに登録されていたメールアドレスです。送信先になります。
	OriginalEmail string
	// NewEmail は、有効化で設定されたメールアドレスです。
	NewEmail    string
	ActivatedAt time.Time
}

// RegisterUseCase は、新規登録を行います。
// 生徒が生徒コードを指定した場合は、仮アカウントの有効化を行い、それ以外は通常登録を行います。
type RegisterUseCase struct {
	roles       repository.UserRoleRepository
	highSchools application.HighSchoolDirectory
	grades      application.GradeDirectory
	accounts    repository.AccountRepository
	eligibility *service.RegistrationEligibilityPolicy
	activation  *service.ProvisionalAccountActivationPolicy
	hasher      service.PasswordHasher
	tx          transaction.TransactionManager
	assembler   *UserDetailAssembler
	notifier    AccountActivationNotifier
}

// NewRegisterUseCase は RegisterUseCase を返します。
func NewRegisterUseCase(
	roles repository.UserRoleRepository,
	highSchools application.HighSchoolDirectory,
	grades application.GradeDirectory,
	accounts repository.AccountRepository,
	eligibility *service.RegistrationEligibilityPolicy,
	activation *service.ProvisionalAccountActivationPolicy,
	hasher service.PasswordHasher,
	tx transaction.TransactionManager,
	assembler *UserDetailAssembler,
	notifier AccountActivationNotifier,
) *RegisterUseCase {
	// 通知先が無いと、有効化の成功後に nil 参照で落ちるため、配線の誤りは起動時に検出する
	if notifier == nil {
		panic("usecase: NewRegisterUseCase の notifier が nil です")
	}

	return &RegisterUseCase{
		roles:       roles,
		highSchools: highSchools,
		grades:      grades,
		accounts:    accounts,
		eligibility: eligibility,
		activation:  activation,
		hasher:      hasher,
		tx:          tx,
		assembler:   assembler,
		notifier:    notifier,
	}
}

// registerInput は、検証済みの入力です。
type registerInput struct {
	cmd      dto.RegisterCommand
	email    valueobject.Email
	password valueobject.RawPassword
	roleID   uint
}

// Execute は、新規登録を実行します。
//
// 概要:
// 通知の失敗は、有効化の成功に影響させません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cmd: 登録の入力
//
// 戻り値:
//   - dto.RegisterResult: 登録の結果
//   - error: 失敗の内容
//
// エラー:
//   - 422: 入力の不正か Domain Error（Messages を持つ AppError）
func (u *RegisterUseCase) Execute(
	ctx context.Context,
	cmd dto.RegisterCommand,
) (dto.RegisterResult, error) {
	result, err := u.register(ctx, cmd)

	return result, toRegisterError(err)
}

func (u *RegisterUseCase) register(
	ctx context.Context,
	cmd dto.RegisterCommand,
) (dto.RegisterResult, error) {
	in, err := u.validate(ctx, cmd)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	if cmd.RoleName == valueobject.RoleNameStudent && isSpecified(cmd.StudentNumber) {
		return u.activate(ctx, in)
	}

	return u.create(ctx, in)
}

// validate は、メールアドレス・パスワードの形式とロールの存在を検証します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cmd: 登録の入力
//
// 戻り値:
//   - registerInput: 検証済みの入力
//   - error: 失敗の内容
//
// エラー:
//   - *registerValidationError: メールアドレスかパスワードが不正
//   - ErrPasswordTooShort: パスワードが短い
//   - ErrPasswordTooLong: パスワードが長い
//   - ErrPasswordConfirmationMismatch: 確認用パスワードが一致しない
//   - ErrInvalidRole: ロールが存在しない
func (u *RegisterUseCase) validate(
	ctx context.Context,
	cmd dto.RegisterCommand,
) (registerInput, error) {
	email, err := valueobject.NewEmail(cmd.Email)
	if err != nil {
		return registerInput{}, newFieldErrors(
			apperror.FieldError{Field: fieldEmail, Message: err.Error()},
		)
	}

	password, err := valueobject.NewRawPassword(cmd.Password)
	if err != nil {
		return registerInput{}, newFieldErrors(
			apperror.FieldError{Field: fieldPassword, Message: err.Error()},
		)
	}

	if err = password.ValidateLength(); err != nil {
		return registerInput{}, err
	}

	// 確認用パスワードが未入力のときも、パスワードと一致しないものとして扱う
	confirmation, err := valueobject.NewRawPassword(cmd.PasswordConfirmation)
	if err != nil || !password.Matches(confirmation) {
		return registerInput{}, domainerrors.ErrPasswordConfirmationMismatch
	}

	roleID, found, err := u.roles.FindByName(ctx, cmd.RoleName)
	if err != nil {
		return registerInput{}, fmt.Errorf("ロールの取得に失敗しました: %w", err)
	}
	if !found {
		return registerInput{}, domainerrors.ErrInvalidRole
	}

	return registerInput{cmd: cmd, email: email, password: password, roleID: roleID}, nil
}
