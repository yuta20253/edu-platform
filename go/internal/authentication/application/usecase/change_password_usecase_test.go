package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
)

const (
	newPassword          = "newsecret123"
	invalidTokenMessage  = "リセットトークンが不正です"
	expiredTokenMessage  = "リセットトークンの有効期限が切れています"
	mismatchMessage      = "新しいパスワード（確認）と一致しません"
	tooShortMessage      = "パスワードは6文字以上で入力してください"
	passwordUpdatedReply = "パスワードを更新しました。"
)

// changeAttributes は PasswordUpdateAttributesRepository の偽物です。
type changeAttributes struct {
	attrs repository.PasswordUpdateAttributes
	err   error
	gotID uint
	inTx  bool
}

func (f *changeAttributes) FindPasswordUpdateAttributes(
	ctx context.Context, id uint,
) (repository.PasswordUpdateAttributes, error) {
	f.gotID, f.inTx = id, inTx(ctx)

	return f.attrs, f.err
}

// changeRoles は、ID 2 のロール名を name とする UserRoleRepository の偽物です。
type changeRoles struct {
	repository.UserRoleRepository

	name  string
	found bool
	err   error
}

func (f *changeRoles) FindByID(context.Context, uint) (string, bool, error) {
	return f.name, f.found, f.err
}

type changeFixture struct {
	accounts *resetAccounts
	roles    *changeRoles
	attrs    *changeAttributes
	tx       *registerTx
	hasher   *txAwareHasher
}

// newChangeFixture は、1時間前に発行したトークンを持つ、違反の無い招待待ちの教員を用意します。
func newChangeFixture(t *testing.T) *changeFixture {
	t.Helper()

	role, gradeID := "teacher", uint(20)
	tx := &registerTx{}

	return &changeFixture{
		accounts: &resetAccounts{account: accountWithToken(t, time.Hour)},
		roles:    &changeRoles{name: role, found: true},
		attrs: &changeAttributes{attrs: repository.PasswordUpdateAttributes{
			Name: "山田太郎", NameKana: "ヤマダタロウ", RoleName: &role,
			HighSchoolExists: true, GradeExists: true, GradeID: &gradeID,
		}},
		tx:     tx,
		hasher: &txAwareHasher{tx: tx},
	}
}

func (f *changeFixture) execute(
	t *testing.T, password, confirmation string,
) (dto.ChangePasswordResult, error) {
	t.Helper()

	uc := usecase.NewChangePasswordUseCase(
		f.accounts, f.roles, &service.PasswordResetLifecyclePolicy{}, fakeDigester{}, resetPeriod(t),
		f.hasher, f.tx, f.attrs, &service.PasswordUpdateValidationPolicy{},
	)

	return uc.Execute(context.Background(), dto.ChangePasswordCommand{
		ResetPasswordToken: resetRawToken, Password: password, PasswordConfirmation: confirmation,
	})
}

// requireRejected は、422の文言が messages で、パスワードを更新していないことを確かめます。
func (f *changeFixture) requireRejected(t *testing.T, err error, messages ...string) {
	t.Helper()

	requireUnprocessable(t, err, messages...)

	if f.accounts.consumeCalls != 0 || f.tx.completed {
		t.Errorf("更新 %d回・コミット=%v, want 更新もコミットもしない", f.accounts.consumeCalls, f.tx.completed)
	}
}

func TestChangePassword(t *testing.T) {
	t.Run("更新", testChangeUpdates)
	t.Run("パスワードの検証", testChangeValidatesPassword)
	t.Run("トークン不一致", testChangeTokenNotFound)
	t.Run("期限切れ", testChangeTokenExpired)
	t.Run("未発行", testChangeTokenNotIssued)
	t.Run("トークンの違反は単独", testChangeTokenViolationAlone)
	t.Run("違反をまとめて返す", testChangeAllViolations)
	t.Run("guardian", testChangeGuardian)
	t.Run("招待待ちの解消", testChangeCompletesInvitation)
	t.Run("二重消費", testChangeAlreadyConsumed)
	t.Run("トランザクション", testChangeInTransaction)
	t.Run("依存先の失敗はそのまま返す", testChangeDependencyErrors)
}

func testChangeUpdates(t *testing.T) {
	f := newChangeFixture(t)

	got, err := f.execute(t, newPassword, newPassword)
	if err != nil || got.Message != passwordUpdatedReply {
		t.Fatalf("Execute() = %+v, %v, want %s", got, err, passwordUpdatedReply)
	}

	a := f.accounts
	if a.consumeCalls != 1 || a.consumedID != 7 || a.consumedHash != "hashed:"+newPassword ||
		a.consumedDigest != "digest:"+resetRawToken || a.gotDigest != a.consumedDigest ||
		f.attrs.gotID != 7 {
		t.Errorf("accounts = %+v, attrs ID = %d", a, f.attrs.gotID)
	}
}

func testChangeValidatesPassword(t *testing.T) {
	long := strings.Repeat("a", 129)
	tests := []struct {
		name, password, confirmation, want string
		sentinel                           error
	}{
		{"確認の不一致", newPassword, "different123", mismatchMessage,
			domainerrors.ErrPasswordConfirmationMismatch},
		{"確認が空", newPassword, "", mismatchMessage, domainerrors.ErrPasswordConfirmationMismatch},
		{"短すぎる", "abc", "abc", tooShortMessage, domainerrors.ErrPasswordTooShort},
		{"空", "", "", tooShortMessage, domainerrors.ErrPasswordTooShort},
		{"パスワードだけが空", "", newPassword, mismatchMessage,
			domainerrors.ErrPasswordConfirmationMismatch},
		{"長すぎる", long, long, "パスワードは128文字以内で入力してください", domainerrors.ErrPasswordTooLong},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newChangeFixture(t)

			_, err := f.execute(t, tt.password, tt.confirmation)

			f.requireRejected(t, err, tt.want)

			if !errors.Is(err, tt.sentinel) || f.hasher.calls != 0 {
				t.Errorf("error = %v・ハッシュ化 %d回, want %v・0回", err, f.hasher.calls, tt.sentinel)
			}
		})
	}
}

// requireTokenError は、トークンの違反だけが返ることを確かめます。
func requireTokenError(
	t *testing.T, f *changeFixture, password string, sentinel error, message string,
) {
	t.Helper()

	_, err := f.execute(t, password, password)

	f.requireRejected(t, err, message)

	if !errors.Is(err, sentinel) {
		t.Errorf("error = %v, want %v", err, sentinel)
	}
}

func testChangeTokenNotFound(t *testing.T) {
	f := newChangeFixture(t)
	f.accounts.account = nil

	requireTokenError(t, f, newPassword, domainerrors.ErrResetTokenNotFound, invalidTokenMessage)
}

func testChangeTokenExpired(t *testing.T) {
	f := newChangeFixture(t)
	f.accounts.account = accountWithToken(t, 7*time.Hour)

	requireTokenError(t, f, newPassword, domainerrors.ErrResetTokenExpired, expiredTokenMessage)
}

func testChangeTokenNotIssued(t *testing.T) {
	f := newChangeFixture(t)
	f.accounts.account.ResetToken = nil

	requireTokenError(t, f, newPassword, domainerrors.ErrResetTokenNotIssued, expiredTokenMessage)
}

func testChangeTokenViolationAlone(t *testing.T) {
	f := newChangeFixture(t)
	f.accounts.account = accountWithToken(t, 7*time.Hour)
	f.attrs.attrs.Name = ""

	requireTokenError(t, f, "abc", domainerrors.ErrResetTokenExpired, expiredTokenMessage)
}

func testChangeAllViolations(t *testing.T) {
	f := newChangeFixture(t)
	f.attrs.attrs.Name = ""
	f.attrs.attrs.HighSchoolExists = false

	_, err := f.execute(t, "abc", "abc")

	f.requireRejected(t, err, "名前を入力してください", "高校を入力してください", tooShortMessage)

	if !errors.Is(err, service.ErrNameBlank) || !errors.Is(err, domainerrors.ErrPasswordTooShort) {
		t.Errorf("error = %v, want 元の違反を辿れる", err)
	}
}

func testChangeGuardian(t *testing.T) {
	f := newChangeFixture(t)
	role := "guardian"
	f.attrs.attrs.RoleName = &role
	f.roles.name, f.roles.found = "", false

	if _, err := f.execute(t, newPassword, newPassword); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if f.accounts.consumeCalls != 1 || !f.accounts.consumedRequired {
		t.Errorf("更新 %d回・招待待ち=%v, want 1回・変更なし（真）",
			f.accounts.consumeCalls, f.accounts.consumedRequired)
	}
}

func testChangeCompletesInvitation(t *testing.T) {
	for _, role := range []string{"admin", "teacher", "student"} {
		t.Run(role, func(t *testing.T) {
			f := newChangeFixture(t)
			f.roles.name = role

			if _, err := f.execute(t, newPassword, newPassword); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}

			if f.accounts.consumedRequired {
				t.Error("passwordResetRequired = true, want false")
			}
		})
	}
}

func testChangeAlreadyConsumed(t *testing.T) {
	f := newChangeFixture(t)
	f.accounts.notConsumed = true

	_, err := f.execute(t, newPassword, newPassword)

	requireUnprocessable(t, err, invalidTokenMessage)

	if !errors.Is(err, domainerrors.ErrResetTokenNotFound) || f.tx.completed {
		t.Errorf("error = %v・コミット=%v, want ErrResetTokenNotFound でロールバック", err, f.tx.completed)
	}
}

func testChangeInTransaction(t *testing.T) {
	f := newChangeFixture(t)

	if _, err := f.execute(t, newPassword, newPassword); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if f.tx.calls != 1 || !f.tx.completed || !f.accounts.findInTx || !f.attrs.inTx ||
		!f.accounts.consumeInTx || f.hasher.calledInTx {
		t.Errorf("tx=%+v 検索=%v 属性=%v 更新=%v ハッシュ化=%v, want 検索から更新まで1回のtx内、ハッシュ化は外",
			f.tx, f.accounts.findInTx, f.attrs.inTx, f.accounts.consumeInTx, f.hasher.calledInTx)
	}
}

func testChangeDependencyErrors(t *testing.T) {
	cause := errors.New("db down")
	tests := map[string]func(*changeFixture){
		"検索":  func(f *changeFixture) { f.accounts.findErr = cause },
		"属性":  func(f *changeFixture) { f.attrs.err = cause },
		"ロール": func(f *changeFixture) { f.roles.err = cause },
		"更新":  func(f *changeFixture) { f.accounts.consumeErr = cause },
		"tx":  func(f *changeFixture) { f.tx.err = cause },
	}

	for name, breakIt := range tests {
		t.Run(name, func(t *testing.T) {
			f := newChangeFixture(t)
			breakIt(f)

			_, err := f.execute(t, newPassword, newPassword)

			requireNotAppError(t, err, cause)
		})
	}
}
