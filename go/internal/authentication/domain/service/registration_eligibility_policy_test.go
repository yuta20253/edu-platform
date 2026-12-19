package service_test

import (
	"errors"
	"testing"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

func uintPtr(v uint) *uint { return &v }

type validateCase struct {
	name          string
	roleName      string
	highSchoolID  *uint
	gradeID       *uint
	studentNumber *valueobject.StudentNumber
	highSchoolOK  bool
	gradeOK       bool
	csvManaged    bool
	wantErr       error
}

func validateCases(t *testing.T) []validateCase {
	t.Helper()

	studentNumber, err := valueobject.NewStudentNumber("ABC-123")
	if err != nil {
		t.Fatalf("NewStudentNumber() error = %v", err)
	}

	return []validateCase{
		{
			name: "studentで高校・学年が揃えば成功", roleName: valueobject.RoleNameStudent,
			highSchoolID: uintPtr(1), gradeID: uintPtr(2), highSchoolOK: true, gradeOK: true,
		},
		{
			name: "teacherで高校・学年が揃えば成功", roleName: valueobject.RoleNameTeacher,
			highSchoolID: uintPtr(1), gradeID: uintPtr(2), highSchoolOK: true, gradeOK: true,
		},
		{name: "adminは高校・学年なしで成功", roleName: valueobject.RoleNameAdmin},
		{
			name: "studentで高校が未指定だとErrRegistrationRequirementNotMet", roleName: valueobject.RoleNameStudent,
			gradeID: uintPtr(2), gradeOK: true, wantErr: domainerrors.ErrRegistrationRequirementNotMet,
		},
		{
			name: "高校が実在しないとErrRegistrationRequirementNotMet", roleName: valueobject.RoleNameStudent,
			highSchoolID: uintPtr(1), gradeID: uintPtr(2), gradeOK: true,
			wantErr: domainerrors.ErrRegistrationRequirementNotMet,
		},
		{
			name: "studentで学年が未指定だとErrRegistrationRequirementNotMet", roleName: valueobject.RoleNameStudent,
			highSchoolID: uintPtr(1), highSchoolOK: true,
			wantErr: domainerrors.ErrRegistrationRequirementNotMet,
		},
		{
			name:         "teacherで学年が高校に属さないとErrRegistrationRequirementNotMet",
			roleName:     valueobject.RoleNameTeacher,
			highSchoolID: uintPtr(1), gradeID: uintPtr(2), highSchoolOK: true,
			wantErr: domainerrors.ErrRegistrationRequirementNotMet,
		},
		{
			name:     "csv_managed校のstudentで生徒コードが無いとErrRegistrationRequirementNotMet",
			roleName: valueobject.RoleNameStudent, highSchoolID: uintPtr(1), highSchoolOK: true,
			csvManaged: true, wantErr: domainerrors.ErrRegistrationRequirementNotMet,
		},
		{
			name: "csv_managed校のstudentは学年なしでも生徒コードがあれば成功", roleName: valueobject.RoleNameStudent,
			highSchoolID: uintPtr(1), studentNumber: &studentNumber, highSchoolOK: true, csvManaged: true,
		},
		{
			name: "csv_managed校のteacherは生徒コードなしで成功", roleName: valueobject.RoleNameTeacher,
			highSchoolID: uintPtr(1), gradeID: uintPtr(2), highSchoolOK: true, gradeOK: true,
			csvManaged: true,
		},
	}
}

func TestRegistrationEligibilityPolicy_Validate(t *testing.T) {
	tests := validateCases(t)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := service.RegistrationEligibilityPolicy{}

			got := policy.Validate(
				valueobject.NewSignUpRoleRequirement(tt.roleName),
				tt.highSchoolID, tt.gradeID, tt.studentNumber, tt.highSchoolOK, tt.gradeOK, tt.csvManaged,
			)
			if !errors.Is(got, tt.wantErr) {
				t.Errorf("Validate() error = %v, want %v", got, tt.wantErr)
			}
		})
	}
}
