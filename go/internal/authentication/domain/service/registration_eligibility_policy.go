package service

import (
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// RegistrationEligibilityPolicy は、通常登録がロール別の要件を満たしているかを判定します。
type RegistrationEligibilityPolicy struct{}

// Validate は、requirement が必須とする項目が揃い、指定された高校・学年が実在するかを検証します。
// 必須項目が未指定なら ErrRegistrationRequirementNotMet、指定された高校が実在しなければ ErrHighSchoolNotFound、
// 指定された学年が高校に属さなければ ErrGradeNotFound を返します。
// highSchoolExists・gradeExists は、それぞれ指定した高校の実在・学年が指定した高校に属することです。
// 不要な項目（管理者の高校・学年、生徒コードで管理される高校の生徒の学年など）は検証しません。
func (RegistrationEligibilityPolicy) Validate(
	requirement valueobject.SignUpRoleRequirement,
	highSchoolID, gradeID *uint,
	studentNumber *valueobject.StudentNumber,
	highSchoolExists bool,
	gradeExists bool,
	highSchoolIsCSVManaged bool,
) error {
	if requirement.RequiresHighSchool() {
		if highSchoolID == nil {
			return domainerrors.ErrRegistrationRequirementNotMet
		}

		if !highSchoolExists {
			return domainerrors.ErrHighSchoolNotFound
		}
	}

	if requirement.RequiresGrade(highSchoolIsCSVManaged) {
		if gradeID == nil {
			return domainerrors.ErrRegistrationRequirementNotMet
		}

		if !gradeExists {
			return domainerrors.ErrGradeNotFound
		}
	}

	if requirement.RequiresStudentNumber(highSchoolIsCSVManaged) && studentNumber == nil {
		return domainerrors.ErrRegistrationRequirementNotMet
	}

	return nil
}
