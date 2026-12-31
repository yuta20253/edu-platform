package service

import (
	"errors"
	"strings"
	"unicode/utf8"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

const maxNameKanaLength = 100

// パスワード更新時の属性の違反です。ロールが無い場合は domainerrors.ErrAccountRoleMissing です。
var (
	// ErrStudentNumberNotAllowed は生徒以外に生徒コードがあることを表します。
	ErrStudentNumberNotAllowed = errors.New("生徒コードは入力しないでください")
	// ErrNameBlank は氏名が空であることを表します。
	ErrNameBlank = errors.New("名前を入力してください")
	// ErrNameKanaBlank は氏名カナが空であることを表します。
	ErrNameKanaBlank = errors.New("氏名カナを入力してください")
	// ErrNameKanaTooLong は氏名カナが100文字超であることを表します。
	ErrNameKanaTooLong = errors.New("氏名カナは100文字以内で入力してください")
	// ErrHighSchoolRequired は生徒・教員に高校が無いことを表します。
	ErrHighSchoolRequired = errors.New("高校を入力してください")
	// ErrGradeRequired は生徒に学年が無いことを表します。
	ErrGradeRequired = errors.New("学年を入力してください")
	// ErrSchoolClassGradeMismatch は学級の学年が本人の学年と違うことを表します。
	ErrSchoolClassGradeMismatch = errors.New("学級の学年が一致しません")
)

// PasswordUpdateValidationPolicy は、パスワード更新の対象ユーザーの他の属性を検証します。
type PasswordUpdateValidationPolicy struct{}

// Validate は、パスワードの更新時に、アカウントの属性の違反をすべて返します。
//
// 概要:
// 空白の判定は、全角空白などの Unicode の空白も空白とみなします。
//
// 引数:
//   - attrs: アカウントの属性
//
// 戻り値:
//   - []error: 違反の一覧。違反が無ければ空
func (p PasswordUpdateValidationPolicy) Validate(
	attrs repository.PasswordUpdateAttributes,
) []error {
	return append(p.validateProfile(attrs), p.validateAffiliation(attrs)...)
}

// validateProfile は、生徒コード・氏名・氏名カナを検証します。
//
// 引数:
//   - attrs: アカウントの属性
//
// 戻り値:
//   - []error: 違反の一覧
//
// エラー:
//   - ErrStudentNumberNotAllowed: 生徒以外が生徒コードを持つ
//   - ErrNameBlank: 氏名が空白
//   - ErrNameKanaBlank: 管理者以外の氏名カナが空白
//   - ErrNameKanaTooLong: 氏名カナが長すぎる
func (PasswordUpdateValidationPolicy) validateProfile(
	attrs repository.PasswordUpdateAttributes,
) []error {
	var errs []error

	if !hasRole(attrs, valueobject.RoleNameStudent) &&
		attrs.StudentNumber != nil && !isBlank(*attrs.StudentNumber) {
		errs = append(errs, ErrStudentNumberNotAllowed)
	}

	if isBlank(attrs.Name) {
		errs = append(errs, ErrNameBlank)
	}

	if !hasRole(attrs, valueobject.RoleNameAdmin) && isBlank(attrs.NameKana) {
		errs = append(errs, ErrNameKanaBlank)
	}

	if utf8.RuneCountInString(attrs.NameKana) > maxNameKanaLength {
		errs = append(errs, ErrNameKanaTooLong)
	}

	return errs
}

// validateAffiliation は、ロール・高校・学年・学級を検証します。
//
// 引数:
//   - attrs: アカウントの属性
//
// 戻り値:
//   - []error: 違反の一覧
//
// エラー:
//   - ErrAccountRoleMissing: ロールが無い
//   - ErrHighSchoolRequired: 生徒・教員に高校が無い
//   - ErrGradeRequired: 生徒に学年が無い
//   - ErrSchoolClassGradeMismatch: 学級の学年とユーザーの学年が違う
func (PasswordUpdateValidationPolicy) validateAffiliation(
	attrs repository.PasswordUpdateAttributes,
) []error {
	var errs []error

	if attrs.RoleName == nil {
		errs = append(errs, domainerrors.ErrAccountRoleMissing)
	}

	isStudent := hasRole(attrs, valueobject.RoleNameStudent)

	if (isStudent || hasRole(attrs, valueobject.RoleNameTeacher)) && !attrs.HighSchoolExists {
		errs = append(errs, ErrHighSchoolRequired)
	}

	if isStudent && !attrs.GradeExists {
		errs = append(errs, ErrGradeRequired)
	}

	if attrs.SchoolClassGradeID != nil && attrs.GradeID != nil &&
		*attrs.SchoolClassGradeID != *attrs.GradeID {
		errs = append(errs, ErrSchoolClassGradeMismatch)
	}

	return errs
}

func hasRole(attrs repository.PasswordUpdateAttributes, role string) bool {
	return attrs.RoleName != nil && *attrs.RoleName == role
}

func isBlank(s string) bool {
	return strings.TrimSpace(s) == ""
}
