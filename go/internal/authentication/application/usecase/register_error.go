package usecase

import (
	"errors"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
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
	domainerrors.ErrHighSchoolNotFound,
	domainerrors.ErrGradeNotFound,
	domainerrors.ErrPasswordConfirmationMismatch,
	domainerrors.ErrPasswordTooShort,
	domainerrors.ErrPasswordTooLong,
	domainerrors.ErrProvisionalAccountNotFound,
	domainerrors.ErrProvisionalAccountAlreadyActivated,
	domainerrors.ErrStudentNumberSchoolMismatch,
	domainerrors.ErrEmailAlreadyTaken,
	domainerrors.ErrAccountRoleMissing,
}

// registerValidationError は、422を返し、errors に入力エラーの文言をすべて並べるエラーです。
// Domain Error から作ったときは、errors.Is で元のDomain Errorを辿れます。
type registerValidationError struct {
	*apperror.ValidationError
	messages []string
	cause    error
}

// Messages は、入力エラーの文言を返します。
//
// 戻り値:
//   - []string: 文言の一覧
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
// ロールが無い仮アカウントは生徒として扱えないため、生徒コードの指定も違反として先に並べます。
func newDomainValidationError(domainErr error) *registerValidationError {
	message := domainErr.Error()
	if errors.Is(domainErr, domainerrors.ErrProvisionalAccountNotFound) ||
		errors.Is(domainErr, domainerrors.ErrStudentNumberSchoolMismatch) {
		message = wrongStudentNumberText
	}

	fields := []apperror.FieldError{{Message: message}}
	if errors.Is(domainErr, domainerrors.ErrAccountRoleMissing) {
		notAllowed := apperror.FieldError{Message: service.ErrStudentNumberNotAllowed.Error()}
		fields = append([]apperror.FieldError{notAllowed}, fields...)
	}

	err := newFieldErrors(fields...)
	err.cause = domainErr

	return err
}

// toRegisterError は、入力エラー・Domain Error を422のエラーにします。
//
// 概要:
// それ以外はそのまま返します。
//
// 引数:
//   - err: 変換するエラー
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 422: err が登録の入力エラーか Domain Error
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
