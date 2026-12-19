package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
)

// fakeJTIGenerator は usecase.JTIGenerator の偽物です。
type fakeJTIGenerator struct {
	jti   string
	err   error
	calls int
}

func (f *fakeJTIGenerator) Generate() (string, error) {
	f.calls++

	return f.jti, f.err
}

// fakeTransactionManager は transaction.TransactionManager の偽物です。
// fn に渡す ctx に印を付け、トランザクション内で呼ばれたことを偽物のRepositoryが判別できるようにします。
type fakeTransactionManager struct {
	calls int
	err   error
}

func (f *fakeTransactionManager) WithinTransaction(
	ctx context.Context, fn func(ctx context.Context) error,
) error {
	f.calls++

	if f.err != nil {
		return f.err
	}

	return fn(context.WithValue(ctx, inTxKey{}, true))
}

type logoutFixture struct {
	accounts *fakeAccountRepo
	jtis     *fakeJTIGenerator
	tx       *fakeTransactionManager
	useCase  *usecase.LogoutUseCase
}

func newLogoutFixture() *logoutFixture {
	f := &logoutFixture{
		accounts: &fakeAccountRepo{},
		jtis:     &fakeJTIGenerator{jti: "new-jti"},
		tx:       &fakeTransactionManager{},
	}
	f.useCase = usecase.NewLogoutUseCase(f.accounts, f.jtis, f.tx)

	return f
}

func TestLogoutUseCase_Execute(t *testing.T) {
	t.Run("jtiが更新される", testLogoutRotatesJTI)
	t.Run("トランザクション内でUpdateJTIが実行される", testLogoutUpdatesInTransaction)
	t.Run("UpdateJTI失敗でエラーを返す", testLogoutUpdateFailure)
	t.Run("jtiの生成に失敗するとUpdateJTIを呼ばずエラーを返す", testLogoutGenerateFailure)
}

// jtiが更新される
func testLogoutRotatesJTI(t *testing.T) {
	f := newLogoutFixture()

	got, err := f.useCase.Execute(context.Background(), dto.LogoutCommand{AccountID: 7})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if f.accounts.updateCalls != 1 || f.accounts.updatedID != 7 || f.accounts.updatedJTI != "new-jti" {
		t.Errorf("UpdateJTI() = %d回 (id %d, jti %q), want 1回 (id 7, jti new-jti)",
			f.accounts.updateCalls, f.accounts.updatedID, f.accounts.updatedJTI)
	}
	if got.Message != "ログアウトしました。" {
		t.Errorf("Message = %q, want ログアウトしました。", got.Message)
	}
}

// トランザクション内でUpdateJTIが実行される
func testLogoutUpdatesInTransaction(t *testing.T) {
	f := newLogoutFixture()

	if _, err := f.useCase.Execute(context.Background(), dto.LogoutCommand{AccountID: 7}); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if f.tx.calls != 1 {
		t.Errorf("WithinTransaction() = %d回, want 1回", f.tx.calls)
	}
	if !f.accounts.updateInTx {
		t.Error("UpdateJTI() がトランザクションの外で呼ばれた")
	}
}

// UpdateJTI失敗でエラーを返す
func testLogoutUpdateFailure(t *testing.T) {
	f := newLogoutFixture()
	boom := errors.New("boom")
	f.accounts.updateErr = boom

	_, err := f.useCase.Execute(context.Background(), dto.LogoutCommand{AccountID: 7})

	if !errors.Is(err, boom) {
		t.Errorf("error = %v, want boom を含むエラー", err)
	}
}

// jtiの生成に失敗するとUpdateJTIを呼ばずエラーを返す
func testLogoutGenerateFailure(t *testing.T) {
	f := newLogoutFixture()
	boom := errors.New("boom")
	f.jtis.err = boom

	_, err := f.useCase.Execute(context.Background(), dto.LogoutCommand{AccountID: 7})

	if !errors.Is(err, boom) {
		t.Errorf("error = %v, want boom を含むエラー", err)
	}
	if f.accounts.updateCalls != 0 || f.tx.calls != 0 {
		t.Errorf("UpdateJTI() %d回・WithinTransaction() %d回, want どちらも0回",
			f.accounts.updateCalls, f.tx.calls)
	}
}
