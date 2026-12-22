package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
)

// fakeResetTokens は ResetTokenGenerator の偽物です。
type fakeResetTokens struct {
	err   error
	calls int
}

func (f *fakeResetTokens) Generate() (string, error) {
	f.calls++

	return resetRawToken, f.err
}

type callerKey struct{}

// joiningTx は、呼び出し側の ctx を引き継いでいるかを記録する TransactionManager の偽物です。
type joiningTx struct {
	registerTx
	fromCaller bool
}

func (f *joiningTx) WithinTransaction(
	ctx context.Context, fn func(ctx context.Context) error,
) error {
	f.fromCaller = ctx.Value(callerKey{}) != nil

	return f.registerTx.WithinTransaction(ctx, fn)
}

func issueToken(
	ctx context.Context, accounts *resetAccounts, tokens *fakeResetTokens, tx *joiningTx,
) (dto.IssuePasswordSetupTokenResult, error) {
	uc := usecase.NewIssuePasswordSetupTokenUseCase(accounts, tokens, fakeDigester{}, tx)

	return uc.Execute(ctx, dto.IssuePasswordSetupTokenCommand{AccountID: 7})
}

func TestIssuePasswordSetupToken(t *testing.T) {
	t.Run("発行", testIssueToken)
	t.Run("不存在", testIssueTokenAccountNotFound)
	t.Run("トランザクション参加", testIssueTokenJoinsTransaction)
	t.Run("依存先の失敗", testIssueTokenDependencyErrors)
}

func testIssueToken(t *testing.T) {
	accounts := &resetAccounts{account: newAccount(t, nil)}

	got, err := issueToken(context.Background(), accounts, &fakeResetTokens{}, &joiningTx{})
	if err != nil || got.RawToken != resetRawToken {
		t.Fatalf("Execute() = %+v, %v, want 生のトークン", got, err)
	}

	if accounts.gotID != 7 || accounts.savedID != 7 ||
		accounts.savedDigest != "digest:"+resetRawToken || time.Since(accounts.savedAt) > time.Minute {
		t.Errorf("accounts = %+v, want ダイジェストと現在の発行日時を保存", accounts)
	}
}

// 退会済みは FindByID が ErrAccountNotFound を返すため、不存在と同じになる
func testIssueTokenAccountNotFound(t *testing.T) {
	accounts, tokens := &resetAccounts{}, &fakeResetTokens{}

	_, err := issueToken(context.Background(), accounts, tokens, &joiningTx{})

	if !errors.Is(err, domainerrors.ErrAccountNotFound) {
		t.Errorf("error = %v, want ErrAccountNotFound", err)
	}

	if tokens.calls != 0 || accounts.saveCalls != 0 {
		t.Errorf("生成 %d回・保存 %d回, want 0回", tokens.calls, accounts.saveCalls)
	}
}

func testIssueTokenJoinsTransaction(t *testing.T) {
	accounts, tx := &resetAccounts{account: newAccount(t, nil)}, &joiningTx{}
	ctx := context.WithValue(context.Background(), callerKey{}, true)

	if _, err := issueToken(ctx, accounts, &fakeResetTokens{}, tx); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	if tx.calls != 1 || !tx.fromCaller || !accounts.saveInTx {
		t.Errorf("tx %d回・呼び出し側のctx=%v・tx内で保存=%v, want 1回・true・true",
			tx.calls, tx.fromCaller, accounts.saveInTx)
	}
}

func testIssueTokenDependencyErrors(t *testing.T) {
	cause := errors.New("down")
	tests := map[string]func(*resetAccounts, *fakeResetTokens){
		"検索": func(a *resetAccounts, _ *fakeResetTokens) { a.findErr = cause },
		"生成": func(_ *resetAccounts, g *fakeResetTokens) { g.err = cause },
		"保存": func(a *resetAccounts, _ *fakeResetTokens) { a.saveErr = cause },
	}

	for name, breakIt := range tests {
		t.Run(name, func(t *testing.T) {
			accounts, tokens := &resetAccounts{account: newAccount(t, nil)}, &fakeResetTokens{}
			breakIt(accounts, tokens)

			got, err := issueToken(context.Background(), accounts, tokens, &joiningTx{})

			if !errors.Is(err, cause) || got.RawToken != "" {
				t.Errorf("Execute() = %+v, %v, want %v", got, err, cause)
			}
		})
	}
}
