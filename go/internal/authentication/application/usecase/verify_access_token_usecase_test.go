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

// fakeTokenVerifier は usecase.TokenVerifier の偽物です。
type fakeTokenVerifier struct {
	claims usecase.TokenClaims
	ok     bool
	gotRaw string
}

func (f *fakeTokenVerifier) Verify(token string) (usecase.TokenClaims, bool) {
	f.gotRaw = token

	return f.claims, f.ok
}

type verifyFixture struct {
	accounts *fakeAccountRepo
	roles    *fakeRoleRepo
	verifier *fakeTokenVerifier
	account  *entity.Account
	useCase  *usecase.VerifyAccessTokenUseCase
}

// newVerifyFixture は、有効なトークン（アカウント7・jti "jti-current"）と、教員のアカウントを用意します。
func newVerifyFixture(t *testing.T) *verifyFixture {
	t.Helper()

	account := newAccount(t, func(in *entity.NewAccountInput) { in.JTI = "jti-current" })
	f := &verifyFixture{
		accounts: &fakeAccountRepo{byID: account},
		roles:    &fakeRoleRepo{names: map[uint]string{2: valueobject.RoleNameTeacher}},
		verifier: &fakeTokenVerifier{
			claims: usecase.TokenClaims{AccountID: 7, JTI: "jti-current"}, ok: true,
		},
		account: account,
	}
	f.useCase = usecase.NewVerifyAccessTokenUseCase(f.accounts, f.roles, f.verifier)

	return f
}

func (f *verifyFixture) execute(t *testing.T) dto.VerifyAccessTokenResult {
	t.Helper()

	got, err := f.useCase.Execute(context.Background(), dto.VerifyAccessTokenQuery{Token: "raw-token"})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	return got
}

func TestVerifyAccessTokenUseCase_Execute(t *testing.T) {
	t.Run("有効なトークンで有効になる", testVerifyValid)
	t.Run("TokenVerifierがokfalseならAccountRepositoryを呼ばず無効", testVerifyTokenRejected)
	t.Run("アカウント不存在・退会済みで無効", testVerifyAccountNotFound)
	t.Run("ErrAccountNotFound以外のエラーはそのまま返す", testVerifyAccountLookupError)
	t.Run("jti不一致で無効", testVerifyJTIMismatch)
	t.Run("guardianで無効", testVerifyGuardian)
	t.Run("ロール取得のエラーはそのまま返す", testVerifyRoleLookupError)
}

// 有効なトークンで有効になる
func testVerifyValid(t *testing.T) {
	f := newVerifyFixture(t)

	got := f.execute(t)

	want := dto.VerifyAccessTokenResult{
		Valid: true, AccountID: 7, RoleName: valueobject.RoleNameTeacher,
	}
	if got != want {
		t.Errorf("Execute() = %+v, want %+v", got, want)
	}
	if f.verifier.gotRaw != "raw-token" || f.accounts.gotID != 7 || f.roles.gotID != 2 {
		t.Errorf("検証したトークン %q・検索したアカウントID %d・ロールID %d, want raw-token・7・2",
			f.verifier.gotRaw, f.accounts.gotID, f.roles.gotID)
	}
}

// TokenVerifierがokfalseならAccountRepositoryを呼ばず無効
func testVerifyTokenRejected(t *testing.T) {
	f := newVerifyFixture(t)
	f.verifier.ok = false

	got := f.execute(t)

	if got != (dto.VerifyAccessTokenResult{}) {
		t.Errorf("Execute() = %+v, want Valid が false の結果", got)
	}
	if f.accounts.findByIDCalls != 0 || f.roles.calls != 0 {
		t.Errorf("アカウント検索 %d回・ロール取得 %d回, want どちらも0回",
			f.accounts.findByIDCalls, f.roles.calls)
	}
}

// アカウント不存在・退会済みで無効
func testVerifyAccountNotFound(t *testing.T) {
	f := newVerifyFixture(t)
	f.accounts.findErr = domainerrors.ErrAccountNotFound

	got := f.execute(t)

	if got != (dto.VerifyAccessTokenResult{}) {
		t.Errorf("Execute() = %+v, want Valid が false の結果", got)
	}
}

// ErrAccountNotFound以外のエラーはそのまま返す
func testVerifyAccountLookupError(t *testing.T) {
	f := newVerifyFixture(t)
	boom := errors.New("boom")
	f.accounts.findErr = boom

	got, err := f.useCase.Execute(context.Background(), dto.VerifyAccessTokenQuery{Token: "raw-token"})

	if !errors.Is(err, boom) {
		t.Errorf("error = %v, want boom を含むエラー", err)
	}
	if got.Valid {
		t.Errorf("Execute() = %+v, want エラーのときに Valid にしない", got)
	}
}

// jti不一致で無効
func testVerifyJTIMismatch(t *testing.T) {
	f := newVerifyFixture(t)
	f.verifier.claims.JTI = "jti-before-logout"

	got := f.execute(t)

	if got != (dto.VerifyAccessTokenResult{}) {
		t.Errorf("Execute() = %+v, want Valid が false の結果", got)
	}
	if f.roles.calls != 0 {
		t.Errorf("ロール取得 %d回, want 0回", f.roles.calls)
	}
}

// guardianで無効
func testVerifyGuardian(t *testing.T) {
	f := newVerifyFixture(t)
	f.roles.names = map[uint]string{} // guardian は found == false になる

	got := f.execute(t)

	if got != (dto.VerifyAccessTokenResult{}) {
		t.Errorf("Execute() = %+v, want Valid が false の結果", got)
	}
}

// ロール取得のエラーはそのまま返す
func testVerifyRoleLookupError(t *testing.T) {
	f := newVerifyFixture(t)
	boom := errors.New("boom")
	f.roles.err = boom

	got, err := f.useCase.Execute(context.Background(), dto.VerifyAccessTokenQuery{Token: "raw-token"})

	if !errors.Is(err, boom) {
		t.Errorf("error = %v, want boom を含むエラー", err)
	}
	if got.Valid {
		t.Errorf("Execute() = %+v, want エラーのときに Valid にしない", got)
	}
}
