package mail_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/mail"
)

var (
	_ usecase.PasswordResetNotifier     = (*mail.AuthNotifier)(nil)
	_ usecase.AccountActivationNotifier = (*mail.AuthNotifier)(nil)
	_ mail.Sender                       = mail.NopSender{}
)

const frontendURL = "http://localhost:3000"

type sentMail struct {
	to, subject, body string
	ctxErr            error
}

// chanSender は、送信の内容をチャネルで知らせる mail.Sender の偽物です。
type chanSender struct {
	sent chan sentMail
	// failure が非nilなら、その結果を Send のエラーにします。
	failure func(to, body string) error
	panics  bool
}

func (s *chanSender) Send(ctx context.Context, to, subject, body string) error {
	s.sent <- sentMail{to: to, subject: subject, body: body, ctxErr: ctx.Err()}

	if s.panics {
		panic("送信基盤の異常: " + to + " " + body)
	}

	if s.failure != nil {
		return s.failure(to, body)
	}

	return nil
}

// chanWriter は、ログの出力をチャネルで知らせます。
type chanWriter chan string

func (w chanWriter) Write(p []byte) (int, error) {
	w <- string(p)

	return len(p), nil
}

func receive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()

	select {
	case v := <-ch:
		return v
	case <-time.After(5 * time.Second):
		t.Fatal("5秒以内に届きませんでした")
		panic("unreachable")
	}
}

func newNotifier(sender *chanSender) (*mail.AuthNotifier, chanWriter) {
	sender.sent = make(chan sentMail, 1)
	logs := make(chanWriter, 1)

	return mail.NewAuthNotifier(frontendURL, sender, slog.New(slog.NewTextHandler(logs, nil))), logs
}

func resetMail() usecase.PasswordResetMail {
	return usecase.PasswordResetMail{AccountID: 7, Email: "taro@example.com", Token: "tok/en 1"}
}

func activationMail() usecase.AccountActivationMail {
	return usecase.AccountActivationMail{
		AccountID: 7, OriginalEmail: "old@example.com", NewEmail: "new@example.com",
	}
}

func TestAuthNotifier(t *testing.T) {
	t.Run("再設定メール", testResetMail)
	t.Run("有効化完了メール", testActivationMail)
	t.Run("ctxのキャンセル", testCanceledContext)
	t.Run("送信失敗", testSendFailure)
	t.Run("ログに出さない", testNoSecretsInLog)
	t.Run("panic", testSenderPanic)
	t.Run("NopSender", func(t *testing.T) {
		if err := (mail.NopSender{}).Send(context.Background(), "a@b", "件名", "本文"); err != nil {
			t.Errorf("Send() error = %v", err)
		}
	})
}

func testResetMail(t *testing.T) {
	sender := &chanSender{}
	notifier, _ := newNotifier(sender)

	if err := notifier.NotifyPasswordResetRequested(context.Background(), resetMail()); err != nil {
		t.Fatalf("NotifyPasswordResetRequested() error = %v", err)
	}

	got := receive(t, sender.sent)
	want := sentMail{
		to: "taro@example.com", subject: "パスワード再設定のご案内",
		body: "パスワード再設定はこちらのリンクからお願いします： " +
			frontendURL + "/password/reset/tok%2Fen%201",
	}
	if got != want {
		t.Errorf("送信 = %+v, want %+v", got, want)
	}
}

func testActivationMail(t *testing.T) {
	sender := &chanSender{}
	notifier, _ := newNotifier(sender)

	if err := notifier.NotifyAccountActivated(context.Background(), activationMail()); err != nil {
		t.Fatalf("NotifyAccountActivated() error = %v", err)
	}

	got := receive(t, sender.sent)
	want := sentMail{
		to: "old@example.com", subject: "[edu platform] アカウントが有効化されました",
		body: "登録されていたアカウント(old@example.com)が、以下のメールアドレスで有効化されました。\n\n" +
			"有効化されたメールアドレス: new@example.com\n\n" +
			"この操作に心当たりがない場合は、学校または管理者にお問い合わせください。",
	}
	if got != want {
		t.Errorf("送信 = %+v, want %+v", got, want)
	}
}

func testCanceledContext(t *testing.T) {
	sender := &chanSender{}
	notifier, _ := newNotifier(sender)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_ = notifier.NotifyPasswordResetRequested(ctx, resetMail())

	if got := receive(t, sender.sent); got.ctxErr != nil {
		t.Errorf("送信の ctx.Err() = %v, want nil", got.ctxErr)
	}
}

func testSendFailure(t *testing.T) {
	sender := &chanSender{failure: func(string, string) error { return errors.New("smtp down") }}
	notifier, logs := newNotifier(sender)

	if err := notifier.NotifyPasswordResetRequested(context.Background(), resetMail()); err != nil {
		t.Errorf("error = %v, want 呼び出し元へ伝えない", err)
	}

	logged := receive(t, logs)
	if !strings.Contains(logged, "level=ERROR") || !strings.Contains(logged, "smtp down") ||
		!strings.Contains(logged, "account_id=7") {
		t.Errorf("ログ = %q, want アカウントと原因をERRORで記録", logged)
	}
}

// requireNoSecrets は、ログにメールアドレスとトークンが無いことを確かめます。
func requireNoSecrets(t *testing.T, logged string) {
	t.Helper()

	secrets := []string{"taro@example.com", "old@example.com", "new@example.com", "tok/en", "tok%2Fen"}
	for _, secret := range secrets {
		if strings.Contains(logged, secret) {
			t.Errorf("ログに %q がある: %s", secret, logged)
		}
	}
}

// 送信基盤のエラーが宛先や本文を含んでいても、ログに出さない
func testNoSecretsInLog(t *testing.T) {
	sends := map[string]func(*mail.AuthNotifier){
		"再設定": func(n *mail.AuthNotifier) {
			_ = n.NotifyPasswordResetRequested(context.Background(), resetMail())
		},
		"有効化完了": func(n *mail.AuthNotifier) {
			_ = n.NotifyAccountActivated(context.Background(), activationMail())
		},
	}

	for name, send := range sends {
		t.Run(name, func(t *testing.T) {
			sender := &chanSender{failure: func(to, body string) error {
				return errors.New("rejected to=" + to + " body=" + body)
			}}
			notifier, logs := newNotifier(sender)

			send(notifier)

			requireNoSecrets(t, receive(t, logs))
		})
	}
}

func testSenderPanic(t *testing.T) {
	sender := &chanSender{panics: true}
	notifier, logs := newNotifier(sender)

	_ = notifier.NotifyPasswordResetRequested(context.Background(), resetMail())

	logged := receive(t, logs)
	if !strings.Contains(logged, "level=ERROR") || !strings.Contains(logged, "送信基盤の異常") {
		t.Errorf("ログ = %q, want panicを記録", logged)
	}

	requireNoSecrets(t, logged)
}
