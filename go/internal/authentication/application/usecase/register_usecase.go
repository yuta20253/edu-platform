package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
)

// 入力エラーのメッセージです。
const (
	nameBlankMessage       = "氏名を入力してください"
	nameKanaBlankMessage   = "氏名カナを入力してください"
	wrongStudentNumberText = "生徒コードが正しくありません"
)

// 入力エラーの FieldError.Field の値です（JSONのキーと同じ）。
const (
	fieldEmail         = "email"
	fieldPassword      = "password"
	fieldStudentNumber = "student_number"
	fieldName          = "name"
	fieldNameKana      = "name_kana"
)

// registerDomainErrors は、422にするDomain Errorです。
var registerDomainErrors = []error{
	domainerrors.ErrInvalidRole,
	domainerrors.ErrRegistrationRequirementNotMet,
	domainerrors.ErrPasswordConfirmationMismatch,
	domainerrors.ErrPasswordTooShort,
	domainerrors.ErrPasswordTooLong,
	domainerrors.ErrProvisionalAccountNotFound,
	domainerrors.ErrProvisionalAccountAlreadyActivated,
	domainerrors.ErrStudentNumberSchoolMismatch,
	domainerrors.ErrEmailAlreadyTaken,
}

// AccountActivationNotifier は、仮アカウントの有効化の完了を、元のメールアドレス宛に通知します。
type AccountActivationNotifier interface {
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

// registerValidationError は、422を返し、errors に入力エラーの文言をすべて並べるエラーです。
// Domain Error から作ったときは、errors.Is で元のDomain Errorを辿れます。
type registerValidationError struct {
	*apperror.ValidationError
	messages []string
	cause    error
}

// Messages は、入力エラーの文言を返します。
func (e *registerValidationError) Messages() []string { return e.messages }

// Unwrap は、元のDomain Errorを返します。入力項目のエラーでは nil です。
func (e *registerValidationError) Unwrap() error { return e.cause }

// newFieldErrors は、項目ごとの入力エラーから registerValidationError を作ります。
func newFieldErrors(fields ...apperror.FieldError) *registerValidationError {
	messages := make([]string, 0, len(fields))
	for _, field := range fields {
		messages = append(messages, field.Message)
	}

	return &registerValidationError{
		ValidationError: apperror.NewValidation(fields), messages: messages,
	}
}

// newDomainValidationError は、Domain Error から registerValidationError を作ります。
// Field は空で、Message は Domain Error の文言です。
// 生徒コードの不存在・学校不一致は、生徒コードの実在や所属学校を推測させないため、同じ文言にします。
func newDomainValidationError(domainErr error) *registerValidationError {
	message := domainErr.Error()
	if errors.Is(domainErr, domainerrors.ErrProvisionalAccountNotFound) ||
		errors.Is(domainErr, domainerrors.ErrStudentNumberSchoolMismatch) {
		message = wrongStudentNumberText
	}

	err := newFieldErrors(apperror.FieldError{Message: message})
	err.cause = domainErr

	return err
}

// toRegisterError は、入力エラー・Domain Error を422のエラーにし、それ以外はそのまま返します。
func toRegisterError(err error) error {
	if err == nil {
		return nil
	}

	var validation *registerValidationError
	if errors.As(err, &validation) {
		return err
	}

	for _, domainErr := range registerDomainErrors {
		if errors.Is(err, domainErr) {
			return newDomainValidationError(domainErr)
		}
	}

	return err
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

// Execute は新規登録を実行します。
// 入力の不正とDomain Errorは、422のエラー（Messages を持つ AppError）で返します。
// 通知の失敗は、有効化の成功に影響させません。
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

// isSpecified は、生徒コードが指定されたか（nil・空白だけでないか）を返します。
func isSpecified(studentNumber *string) bool {
	return studentNumber != nil && strings.TrimSpace(*studentNumber) != ""
}

// validate は、メールアドレス・パスワードの形式とロールの存在を検証します。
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

// create は通常登録を行います。高校・学年の参照はトランザクションの外で行い、作成だけをトランザクションにします。
func (u *RegisterUseCase) create(
	ctx context.Context,
	in registerInput,
) (dto.RegisterResult, error) {
	cmd := in.cmd
	requirement := valueobject.NewSignUpRoleRequirement(cmd.RoleName)

	school, err := u.checkSchool(ctx, requirement, cmd)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	err = u.eligibility.Validate(
		requirement, cmd.HighSchoolID, cmd.GradeID, nil,
		school.highSchoolExists, school.gradeExists, school.csvManaged,
	)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	hash, err := u.hasher.Hash(in.password.Reveal())
	if err != nil {
		return dto.RegisterResult{}, fmt.Errorf("パスワードのハッシュ化に失敗しました: %w", err)
	}

	params := repository.CreateAccountParams{
		Email: in.email, PasswordHash: hash, UserRoleID: in.roleID,
		Name: cmd.Name, NameKana: cmd.NameKana,
	}
	// 管理者は高校・学年を持たないため、送られても保存しない
	if requirement.RequiresHighSchool() {
		params.HighSchoolID, params.GradeID = cmd.HighSchoolID, cmd.GradeID
	}

	var account *entity.Account

	err = u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var createErr error

		account, createErr = u.accounts.Create(ctx, params)

		return createErr
	})
	if err != nil {
		return dto.RegisterResult{}, fmt.Errorf("アカウントの作成に失敗しました: %w", err)
	}

	return u.result(ctx, account, cmd.RoleName, false)
}

// schoolCheck は、通常登録で参照した高校・学年の確認結果です。
type schoolCheck struct {
	highSchoolExists bool
	gradeExists      bool
	csvManaged       bool
}

// checkSchool は、ロールが高校を必要とし、高校が指定されている場合に、高校の実在・生徒コード管理対象か・
// 学年が高校に属するかを参照します。トランザクションの外で呼びます。
func (u *RegisterUseCase) checkSchool(
	ctx context.Context,
	requirement valueobject.SignUpRoleRequirement,
	cmd dto.RegisterCommand,
) (schoolCheck, error) {
	var check schoolCheck

	if !requirement.RequiresHighSchool() || cmd.HighSchoolID == nil {
		return check, nil
	}

	highSchool, found, err := u.highSchools.FindHighSchoolByID(ctx, *cmd.HighSchoolID)
	if err != nil {
		return check, fmt.Errorf("高校の取得に失敗しました: %w", err)
	}

	check.highSchoolExists, check.csvManaged = found, highSchool.CSVManaged

	if !found || !requirement.RequiresGrade(check.csvManaged) || cmd.GradeID == nil {
		return check, nil
	}

	check.gradeExists, err = u.grades.ExistsGradeInHighSchool(ctx, *cmd.HighSchoolID, *cmd.GradeID)
	if err != nil {
		return check, fmt.Errorf("学年の確認に失敗しました: %w", err)
	}

	return check, nil
}

// activate は、生徒コードに一致する仮アカウントを有効化します。
func (u *RegisterUseCase) activate(
	ctx context.Context,
	in registerInput,
) (dto.RegisterResult, error) {
	cmd := in.cmd

	if err := validateActivationNames(cmd); err != nil {
		return dto.RegisterResult{}, err
	}

	number, err := valueobject.NewStudentNumber(*cmd.StudentNumber)
	if err != nil {
		return dto.RegisterResult{}, newFieldErrors(
			apperror.FieldError{Field: fieldStudentNumber, Message: err.Error()},
		)
	}

	highSchool, err := u.findSelectedHighSchool(ctx, cmd.HighSchoolID)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	account, activatedAt, err := u.persistActivation(ctx, in, number, highSchool)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	// Account.Activate はメールアドレスを更新しないため、永続化した新しいメールアドレスを反映する
	originalEmail := account.Email.String()
	account.Email = in.email

	// 通知の失敗は、確定済みの有効化の成功に影響させないため、戻り値は捨てる。
	// 送信に失敗したことの記録は、AccountActivationNotifier の実装の責務であり、ここでは行わない。
	_ = u.notifier.NotifyAccountActivated(ctx, AccountActivationMail{
		AccountID:     account.ID,
		OriginalEmail: originalEmail,
		NewEmail:      in.email.String(),
		ActivatedAt:   activatedAt,
	})

	return u.result(ctx, account, cmd.RoleName, true)
}

// validateActivationNames は、有効化では氏名・氏名カナが必須であることを検証します。
func validateActivationNames(cmd dto.RegisterCommand) error {
	var fields []apperror.FieldError

	if strings.TrimSpace(cmd.Name) == "" {
		fields = append(fields, apperror.FieldError{Field: fieldName, Message: nameBlankMessage})
	}

	if strings.TrimSpace(cmd.NameKana) == "" {
		fields = append(fields, apperror.FieldError{Field: fieldNameKana, Message: nameKanaBlankMessage})
	}

	if len(fields) == 0 {
		return nil
	}

	return newFieldErrors(fields...)
}

// findSelectedHighSchool は、選択された高校を返します。未指定・不存在は ErrRegistrationRequirementNotMet です。
func (u *RegisterUseCase) findSelectedHighSchool(
	ctx context.Context,
	highSchoolID *uint,
) (application.HighSchoolSummary, error) {
	if highSchoolID == nil {
		return application.HighSchoolSummary{}, domainerrors.ErrRegistrationRequirementNotMet
	}

	highSchool, found, err := u.highSchools.FindHighSchoolByID(ctx, *highSchoolID)
	if err != nil {
		return application.HighSchoolSummary{}, fmt.Errorf("高校の取得に失敗しました: %w", err)
	}

	if !found {
		return application.HighSchoolSummary{}, domainerrors.ErrRegistrationRequirementNotMet
	}

	return highSchool, nil
}

// persistActivation は、仮アカウントの検索から永続化までを1つのトランザクションで行い、
// 有効化したアカウントと有効化日時を返します。
func (u *RegisterUseCase) persistActivation(
	ctx context.Context,
	in registerInput,
	number valueobject.StudentNumber,
	highSchool application.HighSchoolSummary,
) (*entity.Account, time.Time, error) {
	var (
		account     *entity.Account
		activatedAt time.Time
	)

	err := u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		found, err := u.accounts.FindByStudentNumber(ctx, number.String())
		if err != nil && !errors.Is(err, domainerrors.ErrAccountNotFound) {
			return fmt.Errorf("仮アカウントの検索に失敗しました: %w", err)
		}

		hash, err := u.hasher.Hash(in.password.Reveal())
		if err != nil {
			return fmt.Errorf("パスワードのハッシュ化に失敗しました: %w", err)
		}

		// 仮アカウントが無い場合、found は nil で、Authorize が ErrProvisionalAccountNotFound を返す
		if err = u.activation.Authorize(found, number, highSchool.ID, highSchool.SchoolCode); err != nil {
			return err
		}

		activatedAt = time.Now()

		if err = found.Activate(activatedAt); err != nil {
			return err
		}

		err = u.accounts.ActivateProvisionalAccount(ctx, found.ID, repository.ActivateAccountParams{
			Email: in.email, PasswordHash: hash, Name: in.cmd.Name, NameKana: in.cmd.NameKana,
			ActivatedAt: activatedAt,
		})
		if err != nil {
			return fmt.Errorf("仮アカウントの有効化に失敗しました: %w", err)
		}

		account = found

		return nil
	})
	if err != nil {
		return nil, time.Time{}, err
	}

	return account, activatedAt, nil
}

// result は、トランザクション確定後に、ユーザー情報一式を合成して RegisterResult にします。
func (u *RegisterUseCase) result(
	ctx context.Context,
	account *entity.Account,
	roleName string,
	activated bool,
) (dto.RegisterResult, error) {
	detail, err := u.assembler.Assemble(ctx, account, roleName)
	if err != nil {
		return dto.RegisterResult{}, err
	}

	return dto.RegisterResult{User: detail, Activated: activated}, nil
}
