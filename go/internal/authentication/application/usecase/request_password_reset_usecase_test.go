package usecase_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
)

const resetRequestedReply = "パスワード変更メールを送信しました。"

// fakeResetNotifier は PasswordResetNotifier の偽物です。
type fakeResetNotifier struct {
	tx  *registerTx
	err error

	mails          []usecase.PasswordResetMail
	afterCommitted bool
}

func (f *fakeResetNotifier) NotifyPasswordResetRequested(
	_ context.Context, mail usecase.PasswordResetMail,
) error {
	f.mails = append(f.mails, mail)
	f.afterCommitted = f.tx.completed && !f.tx.active

	return f.err
}

type requestFixture struct {
	accounts *resetAccounts
	tokens   *fakeResetTokens
	tx       *registerTx
	notifier *fakeResetNotifier
	log      *bytes.Buffer
}

// newRequestFixture は、アドレス taro@example.com のアカウントがある状態を用意します。
func newRequestFixture(t *testing.T) *requestFixture {
	t.Helper()

	tx := &registerTx{}

	return &requestFixture{
		accounts: &resetAccounts{account: newAccount(t, nil)},
		tokens:   &fakeResetTokens{}, tx: tx,
		notifier: &fakeResetNotifier{tx: tx}, log: &bytes.Buffer{},
	}
}

// requireReply は、email の依頼が、固定の成功メッセージになることを確かめます。
func (f *requestFixture) requireReply(t *testing.T, email string) {
	t.Helper()

	uc := usecase.NewRequestPasswordResetUseCase(
		f.accounts, f.tokens, fakeDigester{}, f.tx, f.notifier,
		slog.New(slog.NewTextHandler(f.log, nil)),
	)

	got, err := uc.Execute(context.Background(), dto.RequestPasswordResetCommand{Email: email})
	if err != nil || got.Message != resetRequestedReply {
		t.Errorf("Execute() = %+v, %v, want %s", got, err, resetRequestedReply)
	}
}

// requireNothingSent は、保存も通知もしていないことを確かめます。
func (f *requestFixture) requireNothingSent(t *testing.T) {
	t.Helper()

	if f.accounts.saveCalls != 0 || len(f.notifier.mails) != 0 {
		t.Errorf("保存 %d回・通知 %d件, want 0", f.accounts.saveCalls, len(f.notifier.mails))
	}
}

func TestRequestPasswordReset(t *testing.T) {
	t.Run("ダイジェストを保存して通知", testRequestSavesAndNotifies)
	t.Run("存在しない", testRequestUnknownAccount)
	t.Run("形式不正", testRequestInvalidEmail)
	t.Run("アドレスの正規化", testRequestNormalizesEmail)
	t.Run("内部エラー", testRequestInternalError)
	t.Run("通知の失敗", testRequestNotifyError)
	t.Run("通知先がnil", testNewRequestPasswordResetUseCaseNilNotifier)
}

// 通知先が無いと存在するアドレスだけが失敗するため、起動時に検出する
func testNewRequestPasswordResetUseCaseNilNotifier(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("NewRequestPasswordResetUseCase() が panic しない")
		}
	}()

	f := newRequestFixture(t)
	usecase.NewRequestPasswordResetUseCase(
		f.accounts, f.tokens, fakeDigester{}, f.tx, nil, slog.New(slog.DiscardHandler),
	)
}

func testRequestSavesAndNotifies(t *testing.T) {
	f := newRequestFixture(t)

	f.requireReply(t, "taro@example.com")

	a := f.accounts
	if a.saveCalls != 1 || a.savedID != 7 || a.savedDigest != "digest:"+resetRawToken || !a.saveInTx {
		t.Errorf("accounts = %+v, want tx内でダイジェストを保存", a)
	}

	want := usecase.PasswordResetMail{
		AccountID: 7, Email: "taro@example.com", Token: resetRawToken, IssuedAt: a.savedAt,
	}
	if len(f.notifier.mails) != 1 || f.notifier.mails[0] != want || !f.notifier.afterCommitted {
		t.Errorf("通知 = %+v（確定後=%v）, want %+v", f.notifier.mails, f.notifier.afterCommitted, want)
	}
}

// 退会済みは FindByEmail が ErrAccountNotFound を返すため、存在しない場合と同じになる
func testRequestUnknownAccount(t *testing.T) {
	f := newRequestFixture(t)
	f.accounts.account = nil

	f.requireReply(t, "none@example.com")

	f.requireNothingSent(t)

	if f.tokens.calls != 0 || f.tx.calls != 0 || f.log.Len() != 0 {
		t.Errorf("生成 %d回・tx %d回・ログ %q, want なし", f.tokens.calls, f.tx.calls, f.log.String())
	}
}

func testRequestInvalidEmail(t *testing.T) {
	for _, email := range []string{"", "   ", "not-an-email", "a @b"} {
		f := newRequestFixture(t)

		f.requireReply(t, email)

		f.requireNothingSent(t)

		if f.accounts.findCalls != 0 {
			t.Errorf("%q: 検索 %d回, want 0回", email, f.accounts.findCalls)
		}
	}
}

func testRequestNormalizesEmail(t *testing.T) {
	tests := map[string]string{
		"a@b": "a@b", "山田@example.com": "山田@example.com", "  Taro@Example.COM \n": "taro@example.com",
	}

	for input, want := range tests {
		f := newRequestFixture(t)

		f.requireReply(t, input)

		if f.accounts.gotEmail != want {
			t.Errorf("検索したアドレス = %q, want %q", f.accounts.gotEmail, want)
		}
	}
}

func testRequestInternalError(t *testing.T) {
	cause := errors.New("down")
	tests := map[string]func(*requestFixture){
		"検索":   func(f *requestFixture) { f.accounts.findErr = cause },
		"生成":   func(f *requestFixture) { f.tokens.err = cause },
		"保存":   func(f *requestFixture) { f.accounts.saveErr = cause },
		"コミット": func(f *requestFixture) { f.tx.err = cause },
	}

	for name, breakIt := range tests {
		t.Run(name, func(t *testing.T) {
			f := newRequestFixture(t)
			breakIt(f)

			f.requireReply(t, "taro@example.com")

			logged := f.log.String()
			if !strings.Contains(logged, "level=ERROR") || !strings.Contains(logged, "down") {
				t.Errorf("ログ = %q, want 原因をERRORで記録", logged)
			}

			if strings.Contains(logged, "taro@example.com") || strings.Contains(logged, resetRawToken) {
				t.Errorf("ログにメールアドレスかトークンがある: %q", logged)
			}

			if len(f.notifier.mails) != 0 {
				t.Errorf("通知 %d件, want 0件", len(f.notifier.mails))
			}
		})
	}
}

func testRequestNotifyError(t *testing.T) {
	f := newRequestFixture(t)
	f.notifier.err = errors.New("down")

	f.requireReply(t, "taro@example.com")
}
