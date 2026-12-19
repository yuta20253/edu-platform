package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

const loginFailureMessage = "メールアドレスまたはパスワードが違います"

// inTxKey は、fakeTransactionManager が fn に渡す ctx に付ける印です。
type inTxKey struct{}

// fakeAccountRepo は repository.AccountRepository の偽物です。使わない操作は零値を返します。
type fakeAccountRepo struct {
	byEmail *entity.Account
	byID    *entity.Account
	// findErr が非nilなら、FindByID・FindByEmail がこのエラーを返します。
	findErr error
	// updateErr が非nilなら、UpdateJTI がこのエラーを返します。
	updateErr error

	findByEmailCalls int
	findByIDCalls    int
	gotEmail         string
	gotID            uint

	updateCalls int
	updatedID   uint
	updatedJTI  string
	updateInTx  bool
}

func (f *fakeAccountRepo) FindByID(_ context.Context, id uint) (*entity.Account, error) {
	f.findByIDCalls++
	f.gotID = id

	if f.findErr != nil {
		return nil, f.findErr
	}

	return f.byID, nil
}

func (f *fakeAccountRepo) FindByEmail(
	_ context.Context, email valueobject.Email,
) (*entity.Account, error) {
	f.findByEmailCalls++
	f.gotEmail = email.String()

	if f.findErr != nil {
		return nil, f.findErr
	}

	return f.byEmail, nil
}

func (*fakeAccountRepo) FindByResetToken(context.Context, string) (*entity.Account, error) {
	return nil, nil
}

func (*fakeAccountRepo) FindByStudentNumber(context.Context, string) (*entity.Account, error) {
	return nil, nil
}

func (*fakeAccountRepo) Create(
	context.Context, repository.CreateAccountParams,
) (*entity.Account, error) {
	return nil, nil
}

func (*fakeAccountRepo) ActivateProvisionalAccount(
	context.Context, uint, repository.ActivateAccountParams,
) error {
	return nil
}

func (f *fakeAccountRepo) UpdateJTI(ctx context.Context, accountID uint, newJTI string) error {
	f.updateCalls++
	f.updatedID = accountID
	f.updatedJTI = newJTI
	f.updateInTx = ctx.Value(inTxKey{}) != nil

	return f.updateErr
}

func (*fakeAccountRepo) SaveResetToken(context.Context, uint, string, time.Time) error {
	return nil
}

func (*fakeAccountRepo) UpdatePasswordAndConsumeResetToken(
	context.Context, uint, string, string, bool,
) (bool, error) {
	return false, nil
}

// fakeRoleRepo は repository.UserRoleRepository の偽物です。names に無いIDは found == false です。
type fakeRoleRepo struct {
	names map[uint]string
	err   error
	calls int
	gotID uint
}

func (*fakeRoleRepo) FindByName(context.Context, string) (uint, bool, error) {
	return 0, false, nil
}

func (f *fakeRoleRepo) FindByID(_ context.Context, id uint) (string, bool, error) {
	f.calls++
	f.gotID = id

	if f.err != nil {
		return "", false, f.err
	}

	name, found := f.names[id]

	return name, found, nil
}

// fakeHasher は service.PasswordHasher の偽物です。ハッシュは "hashed:" + 平文 です。
type fakeHasher struct{}

func (fakeHasher) Hash(raw string) (string, error) { return "hashed:" + raw, nil }

func (fakeHasher) Verify(hash, raw string) (bool, error) { return hash == "hashed:"+raw, nil }

// fakeIssuer は usecase.TokenIssuer の偽物です。
type fakeIssuer struct {
	token     string
	expiresAt time.Time
	err       error

	calls      int
	gotAccount uint
	gotJTI     string
}

func (f *fakeIssuer) Issue(
	_ context.Context, accountID uint, jti string,
) (string, time.Time, error) {
	f.calls++
	f.gotAccount = accountID
	f.gotJTI = jti

	if f.err != nil {
		return "", time.Time{}, f.err
	}

	return f.token, f.expiresAt, nil
}

// loginFixture は、LoginUseCase とその依存の偽物です。アカウントは教員（ロールID 2）です。
type loginFixture struct {
	accounts  *fakeAccountRepo
	roles     *fakeRoleRepo
	issuer    *fakeIssuer
	assembler *assemblerFixture
	account   *entity.Account
	useCase   *usecase.LoginUseCase
}

func newLoginFixture(t *testing.T) *loginFixture {
	t.Helper()

	account := newAccount(t, func(in *entity.NewAccountInput) {
		in.PasswordHash = "hashed:secret123"
		in.JTI = "jti-current"
	})
	f := &loginFixture{
		accounts: &fakeAccountRepo{byEmail: account},
		roles:    &fakeRoleRepo{names: map[uint]string{2: valueobject.RoleNameTeacher}},
		issuer: &fakeIssuer{
			token:     "signed-token",
			expiresAt: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC),
		},
		assembler: newAssemblerFixture(),
		account:   account,
	}
	f.useCase = usecase.NewLoginUseCase(
		f.accounts, f.roles, service.NewCredentialVerificationService(fakeHasher{}),
		f.issuer, f.assembler.assembler,
	)

	return f
}

// requireUnauthorized は、err が指定のメッセージの UnauthorizedError であることを確かめます。
func requireUnauthorized(t *testing.T, err error, message string) {
	t.Helper()

	var unauthorized *usecase.UnauthorizedError
	if !errors.As(err, &unauthorized) {
		t.Fatalf("error = %v, want *UnauthorizedError", err)
	}
	if unauthorized.Error() != message {
		t.Errorf("message = %q, want %q", unauthorized.Error(), message)
	}
}

func TestLoginUseCase_Execute(t *testing.T) {
	t.Run("正常系", testLoginSuccess)
	t.Run("入力が不正なとき", testLoginInvalidInput)
	t.Run("メールアドレス不存在でUnauthorizedError", testLoginEmailNotFound)
	t.Run("パスワード不一致でUnauthorizedError", testLoginPasswordMismatch)
	t.Run("guardianロールでUnauthorizedError", testLoginGuardianRole)
	t.Run("発行にaccount.JTIが渡されjtiは更新されない", testLoginIssuesWithCurrentJTI)
	t.Run("検索・ロール取得・発行・合成の失敗はUnauthorizedErrorにならない", testLoginInfrastructureErrors)
}

// 正常系
func testLoginSuccess(t *testing.T) {
	f := newLoginFixture(t)

	got, err := f.useCase.Execute(
		context.Background(), dto.LoginQuery{Email: " Taro@Example.com ", Password: "secret123"},
	)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if f.accounts.gotEmail != "taro@example.com" {
		t.Errorf("検索したメールアドレス = %q, want 正規化した taro@example.com", f.accounts.gotEmail)
	}
	if got.Token != "signed-token" || !got.ExpiresAt.Equal(f.issuer.expiresAt) {
		t.Errorf("Token = %q, ExpiresAt = %v, want 発行結果", got.Token, got.ExpiresAt)
	}
	if got.User.AccountID != 7 || got.User.RoleName != valueobject.RoleNameTeacher ||
		got.User.RoleID != 2 || got.User.Email != "taro@example.com" {
		t.Errorf("User = %+v, want アカウントとロールの内容", got.User)
	}
	if got.User.Profile.Name != "山田太郎" || got.User.TeacherPermission == nil ||
		got.User.TeacherPermission.ID != 30 {
		t.Errorf("User = %+v, want UserDetailAssembler が合成した内容", got.User)
	}
	if f.roles.gotID != 2 {
		t.Errorf("ロールの検索ID = %d, want 2", f.roles.gotID)
	}
}

// 入力が不正なとき
func testLoginInvalidInput(t *testing.T) {
	tests := []struct {
		name  string
		query dto.LoginQuery
	}{
		{"メールアドレスの形式が不正", dto.LoginQuery{Email: "no-at-mark", Password: "secret123"}},
		{"メールアドレスが空", dto.LoginQuery{Email: "", Password: "secret123"}},
		{"パスワードが空", dto.LoginQuery{Email: "taro@example.com", Password: ""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newLoginFixture(t)

			_, err := f.useCase.Execute(context.Background(), tt.query)

			requireUnauthorized(t, err, loginFailureMessage)

			if f.accounts.findByEmailCalls != 0 || f.issuer.calls != 0 {
				t.Errorf("検索 %d回・発行 %d回, want どちらも呼ばれない",
					f.accounts.findByEmailCalls, f.issuer.calls)
			}
		})
	}
}

// メールアドレス不存在でUnauthorizedError
func testLoginEmailNotFound(t *testing.T) {
	f := newLoginFixture(t)
	f.accounts.findErr = domainerrors.ErrAccountNotFound

	_, err := f.useCase.Execute(
		context.Background(), dto.LoginQuery{Email: "nobody@example.com", Password: "secret123"},
	)

	requireUnauthorized(t, err, loginFailureMessage)

	if f.issuer.calls != 0 {
		t.Errorf("発行 %d回, want 0回", f.issuer.calls)
	}
}

// パスワード不一致でUnauthorizedError
func testLoginPasswordMismatch(t *testing.T) {
	f := newLoginFixture(t)

	_, err := f.useCase.Execute(
		context.Background(), dto.LoginQuery{Email: "taro@example.com", Password: "wrong-password"},
	)

	requireUnauthorized(t, err, loginFailureMessage)

	if f.roles.calls != 0 || f.issuer.calls != 0 {
		t.Errorf("ロール取得 %d回・発行 %d回, want どちらも呼ばれない", f.roles.calls, f.issuer.calls)
	}
}

// guardianロールでUnauthorizedError
func testLoginGuardianRole(t *testing.T) {
	f := newLoginFixture(t)
	f.roles.names = map[uint]string{} // guardian は found == false になる

	_, err := f.useCase.Execute(
		context.Background(), dto.LoginQuery{Email: "taro@example.com", Password: "secret123"},
	)

	requireUnauthorized(t, err, loginFailureMessage)

	if f.issuer.calls != 0 {
		t.Errorf("発行 %d回, want 0回", f.issuer.calls)
	}
}

// 発行にaccount.JTIが渡されjtiは更新されない
func testLoginIssuesWithCurrentJTI(t *testing.T) {
	f := newLoginFixture(t)

	if _, err := f.useCase.Execute(
		context.Background(), dto.LoginQuery{Email: "taro@example.com", Password: "secret123"},
	); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if f.issuer.calls != 1 || f.issuer.gotAccount != 7 || f.issuer.gotJTI != "jti-current" {
		t.Errorf("Issue() 呼び出し = %d回 (account %d, jti %q), want 1回 (account 7, jti jti-current)",
			f.issuer.calls, f.issuer.gotAccount, f.issuer.gotJTI)
	}
	if f.accounts.updateCalls != 0 {
		t.Errorf("UpdateJTI() = %d回, want 0回（ログインでjtiを更新しない）", f.accounts.updateCalls)
	}
}

// 検索・ロール取得・発行・合成の失敗はUnauthorizedErrorにならない
func testLoginInfrastructureErrors(t *testing.T) {
	boom := errors.New("boom")
	query := dto.LoginQuery{Email: "taro@example.com", Password: "secret123"}

	tests := []struct {
		name     string
		breakDep func(f *loginFixture)
	}{
		{"アカウントの検索", func(f *loginFixture) { f.accounts.findErr = boom }},
		{"ロールの取得", func(f *loginFixture) { f.roles.err = boom }},
		{"トークンの発行", func(f *loginFixture) { f.issuer.err = boom }},
		{"ユーザー情報の合成", func(f *loginFixture) { f.assembler.profiles.err = boom }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newLoginFixture(t)
			tt.breakDep(f)

			_, err := f.useCase.Execute(context.Background(), query)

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
