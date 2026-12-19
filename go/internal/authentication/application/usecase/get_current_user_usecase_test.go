package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

const unauthenticatedMessage = "ログインしてください"

type getCurrentUserFixture struct {
	accounts  *fakeAccountRepo
	roles     *fakeRoleRepo
	assembler *assemblerFixture
	useCase   *usecase.GetCurrentUserUseCase
}

// newGetCurrentUserFixture は、アカウント7（教員・ロールID 2）を用意します。
func newGetCurrentUserFixture(t *testing.T) *getCurrentUserFixture {
	t.Helper()

	f := &getCurrentUserFixture{
		accounts:  &fakeAccountRepo{byID: newAccount(t, func(*entity.NewAccountInput) {})},
		roles:     &fakeRoleRepo{names: map[uint]string{2: valueobject.RoleNameTeacher}},
		assembler: newAssemblerFixture(),
	}
	f.useCase = usecase.NewGetCurrentUserUseCase(f.accounts, f.roles, f.assembler.assembler)

	return f
}

func TestGetCurrentUserUseCase_Execute(t *testing.T) {
	t.Run("正常系", testGetCurrentUserSuccess)
	t.Run("アカウント不存在でUnauthorizedError", testGetCurrentUserAccountNotFound)
	t.Run("guardianでUnauthorizedError", testGetCurrentUserGuardian)
	t.Run("検索・ロール取得・合成の失敗はUnauthorizedErrorにならない", testGetCurrentUserInfrastructureErrors)
}

// 正常系
func testGetCurrentUserSuccess(t *testing.T) {
	f := newGetCurrentUserFixture(t)

	got, err := f.useCase.Execute(context.Background(), dto.GetCurrentUserQuery{AccountID: 7})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if f.accounts.gotID != 7 || f.roles.gotID != 2 {
		t.Errorf("検索したアカウントID %d・ロールID %d, want 7・2", f.accounts.gotID, f.roles.gotID)
	}
	if got.User.AccountID != 7 || got.User.RoleName != valueobject.RoleNameTeacher ||
		got.User.Email != "taro@example.com" {
		t.Errorf("User = %+v, want アカウントとロールの内容", got.User)
	}
	if got.User.Profile.Name != "山田太郎" || got.User.TeacherPermission == nil ||
		got.User.TeacherPermission.ID != 30 {
		t.Errorf("User = %+v, want UserDetailAssembler が合成した内容", got.User)
	}
	if f.assembler.profiles.gotID != 7 {
		t.Errorf("プロフィールの検索ID = %d, want 7", f.assembler.profiles.gotID)
	}
}

// アカウント不存在でUnauthorizedError
func testGetCurrentUserAccountNotFound(t *testing.T) {
	f := newGetCurrentUserFixture(t)
	f.accounts.findErr = domainerrors.ErrAccountNotFound

	_, err := f.useCase.Execute(context.Background(), dto.GetCurrentUserQuery{AccountID: 7})

	requireUnauthorized(t, err, unauthenticatedMessage)

	if f.roles.calls != 0 {
		t.Errorf("ロール取得 %d回, want 0回", f.roles.calls)
	}
}

// guardianでUnauthorizedError
func testGetCurrentUserGuardian(t *testing.T) {
	f := newGetCurrentUserFixture(t)
	f.roles.names = map[uint]string{} // guardian は found == false になる

	_, err := f.useCase.Execute(context.Background(), dto.GetCurrentUserQuery{AccountID: 7})

	requireUnauthorized(t, err, unauthenticatedMessage)

	if f.assembler.profiles.gotID != 0 {
		t.Error("ユーザー情報の合成が呼ばれた")
	}
}

// 検索・ロール取得・合成の失敗はUnauthorizedErrorにならない
func testGetCurrentUserInfrastructureErrors(t *testing.T) {
	boom := errors.New("boom")

	tests := []struct {
		name     string
		breakDep func(f *getCurrentUserFixture)
	}{
		{"アカウントの検索", func(f *getCurrentUserFixture) { f.accounts.findErr = boom }},
		{"ロールの取得", func(f *getCurrentUserFixture) { f.roles.err = boom }},
		{"ユーザー情報の合成", func(f *getCurrentUserFixture) { f.assembler.profiles.err = boom }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newGetCurrentUserFixture(t)
			tt.breakDep(f)

			_, err := f.useCase.Execute(context.Background(), dto.GetCurrentUserQuery{AccountID: 7})

			if !errors.Is(err, boom) {
				t.Fatalf("error = %v, want boom を含むエラー", err)
			}

			var unauthorized *usecase.UnauthorizedError
			if errors.As(err, &unauthorized) {
				t.Errorf("error = %v, want UnauthorizedError にしない", err)
			}
		})
	}
}
