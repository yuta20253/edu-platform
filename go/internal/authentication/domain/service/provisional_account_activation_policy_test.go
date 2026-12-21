package service_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

const (
	policyHighSchoolID      = uint(10)
	policySchoolCode        = "ABC"
	policyStudentNumber     = "ABC-001"
	otherPolicyHighSchoolID = uint(11)
	otherPolicySchoolCode   = "XYZ"
)

// newProvisionalAccount は、仮アカウント（招待待ちで未有効化）を返します。mutate で入力を変えられます。
func newProvisionalAccount(t *testing.T, mutate func(*entity.NewAccountInput)) *entity.Account {
	t.Helper()

	email, err := valueobject.NewEmail("provisional@example.com")
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}

	schoolID := policyHighSchoolID
	in := entity.NewAccountInput{
		ID: 5, Email: email, PasswordHash: "hash", UserRoleID: 1, JTI: "jti",
		HighSchoolID: &schoolID, PasswordResetRequired: true,
	}
	if mutate != nil {
		mutate(&in)
	}

	account, err := entity.NewAccount(in)
	if err != nil {
		t.Fatalf("NewAccount() error = %v", err)
	}

	return account
}

type authorizeCase struct {
	name       string
	account    *entity.Account
	schoolID   uint
	schoolCode string
	wantErr    error
}

func authorizeCases(t *testing.T) []authorizeCase {
	t.Helper()

	otherSchoolID := otherPolicyHighSchoolID

	return []authorizeCase{
		{
			name: "すべて満たせばnil", account: newProvisionalAccount(t, nil),
			schoolID: policyHighSchoolID, schoolCode: policySchoolCode,
		},
		{
			name: "仮アカウントがnilならErrProvisionalAccountNotFound", account: nil,
			schoolID: policyHighSchoolID, schoolCode: policySchoolCode,
			wantErr: domainerrors.ErrProvisionalAccountNotFound,
		},
		{
			name: "所属高校が選択高校と違えばErrStudentNumberSchoolMismatch",
			account: newProvisionalAccount(t, func(in *entity.NewAccountInput) {
				in.HighSchoolID = &otherSchoolID
			}),
			schoolID: policyHighSchoolID, schoolCode: policySchoolCode,
			wantErr: domainerrors.ErrStudentNumberSchoolMismatch,
		},
		{
			name:     "所属高校が無ければErrStudentNumberSchoolMismatch",
			account:  newProvisionalAccount(t, func(in *entity.NewAccountInput) { in.HighSchoolID = nil }),
			schoolID: policyHighSchoolID, schoolCode: policySchoolCode,
			wantErr: domainerrors.ErrStudentNumberSchoolMismatch,
		},
		{
			name: "学校コード不一致ならErrStudentNumberSchoolMismatch", account: newProvisionalAccount(t, nil),
			schoolID: policyHighSchoolID, schoolCode: otherPolicySchoolCode,
			wantErr: domainerrors.ErrStudentNumberSchoolMismatch,
		},
		{
			name:     "ロール無し",
			account:  newProvisionalAccount(t, func(in *entity.NewAccountInput) { in.UserRoleID = 0 }),
			schoolID: policyHighSchoolID, schoolCode: policySchoolCode,
			wantErr: domainerrors.ErrAccountRoleMissing,
		},
	}
}

// activatedAuthorizeCases は、有効化済みの仮アカウントのケースです。
func activatedAuthorizeCases(t *testing.T) []authorizeCase {
	t.Helper()

	activatedAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	otherSchoolID := otherPolicyHighSchoolID

	return []authorizeCase{
		{
			name: "有効化済みかつ学校コード不一致ならErrStudentNumberSchoolMismatch",
			account: newProvisionalAccount(t, func(in *entity.NewAccountInput) {
				in.PasswordResetRequired = false
				in.ActivatedAt = &activatedAt
			}),
			schoolID: policyHighSchoolID, schoolCode: otherPolicySchoolCode,
			wantErr: domainerrors.ErrStudentNumberSchoolMismatch,
		},
		{
			name: "有効化済みかつ所属高校が違えばErrStudentNumberSchoolMismatch",
			account: newProvisionalAccount(t, func(in *entity.NewAccountInput) {
				in.PasswordResetRequired = false
				in.ActivatedAt = &activatedAt
				in.HighSchoolID = &otherSchoolID
			}),
			schoolID: policyHighSchoolID, schoolCode: policySchoolCode,
			wantErr: domainerrors.ErrStudentNumberSchoolMismatch,
		},
		{
			name: "有効化済みならErrProvisionalAccountAlreadyActivated",
			account: newProvisionalAccount(t, func(in *entity.NewAccountInput) {
				in.PasswordResetRequired = false
				in.ActivatedAt = &activatedAt
			}),
			schoolID: policyHighSchoolID, schoolCode: policySchoolCode,
			wantErr: domainerrors.ErrProvisionalAccountAlreadyActivated,
		},
		{
			name: "有効化済みでロールが無ければErrProvisionalAccountAlreadyActivated",
			account: newProvisionalAccount(t, func(in *entity.NewAccountInput) {
				in.PasswordResetRequired = false
				in.ActivatedAt = &activatedAt
				in.UserRoleID = 0
			}),
			schoolID: policyHighSchoolID, schoolCode: policySchoolCode,
			wantErr: domainerrors.ErrProvisionalAccountAlreadyActivated,
		},
	}
}

func TestProvisionalAccountActivationPolicy_Authorize(t *testing.T) {
	tests := append(authorizeCases(t), activatedAuthorizeCases(t)...)

	studentNumber, err := valueobject.NewStudentNumber(policyStudentNumber)
	if err != nil {
		t.Fatalf("NewStudentNumber() error = %v", err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := service.ProvisionalAccountActivationPolicy{}

			got := policy.Authorize(tt.account, studentNumber, tt.schoolID, tt.schoolCode)
			if !errors.Is(got, tt.wantErr) {
				t.Errorf("Authorize() error = %v, want %v", got, tt.wantErr)
			}
		})
	}
}
