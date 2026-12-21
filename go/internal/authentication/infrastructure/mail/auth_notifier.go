// Package mail は authentication Context のメール通知の組み立てと、送信の委譲先（Sender）を提供します。
package mail

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
)

// 件名と本文は、Rails 現行のメールと同じ内容です。
const (
	passwordResetSubject = "パスワード再設定のご案内"
	passwordResetBody    = "パスワード再設定はこちらのリンクからお願いします： "
	activationSubject    = "[edu platform] アカウントが有効化されました"
	activationBodyFormat = "登録されていたアカウント(%s)が、以下のメールアドレスで有効化されました。\n\n" +
		"有効化されたメールアドレス: %s\n\n" +
		"この操作に心当たりがない場合は、学校または管理者にお問い合わせください。"
)

// redacted は、ログに出してはいけない値を置き換える文字列です。
const redacted = "[REDACTED]"

// Sender はメールの実送信です。
type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}

// NopSender は何も送らない Sender です。
type NopSender struct{}

// Send は何もせず nil を返します。
func (NopSender) Send(context.Context, string, string, string) error { return nil }

// AuthNotifier は認証のメールを組み立て、Sender へ送信を委ねます。
// 送信はベストエフォートで、リクエストとは別の goroutine で行います。
type AuthNotifier struct {
	frontendURL string
	sender      Sender
	logger      *slog.Logger
}

// NewAuthNotifier は AuthNotifier を返します。frontendURL はリンクの基点です。
func NewAuthNotifier(frontendURL string, sender Sender, logger *slog.Logger) *AuthNotifier {
	return &AuthNotifier{frontendURL: frontendURL, sender: sender, logger: logger}
}

// message は、送信する1通と、ログに出してはいけない値です。
type message struct {
	accountID         uint
	to, subject, body string
	secrets           []string
}

// NotifyPasswordResetRequested は、パスワード再設定のメールを送ります。
// 送信の失敗は記録だけして、常に nil を返します。
func (n *AuthNotifier) NotifyPasswordResetRequested(
	_ context.Context,
	mail usecase.PasswordResetMail,
) error {
	escaped := url.PathEscape(mail.Token)

	n.send(message{
		accountID: mail.AccountID, to: mail.Email, subject: passwordResetSubject,
		body:    passwordResetBody + n.frontendURL + "/password/reset/" + escaped,
		secrets: []string{mail.Email, mail.Token, escaped},
	})

	return nil
}

// NotifyAccountActivated は、仮アカウントの有効化の完了を、元のメールアドレス宛に送ります。
// 送信の失敗は記録だけして、常に nil を返します。
func (n *AuthNotifier) NotifyAccountActivated(
	_ context.Context,
	mail usecase.AccountActivationMail,
) error {
	n.send(message{
		accountID: mail.AccountID, to: mail.OriginalEmail, subject: activationSubject,
		body:    fmt.Sprintf(activationBodyFormat, mail.OriginalEmail, mail.NewEmail),
		secrets: []string{mail.OriginalEmail, mail.NewEmail},
	})

	return nil
}

// send は、別の goroutine で m を送ります。
// 送信はリクエストが終わった後も続けるため、リクエストの ctx は引き継ぎません。
func (n *AuthNotifier) send(m message) {
	go func() {
		ctx := context.Background()

		// 送信基盤の panic でプロセスを落とさない
		defer func() {
			if r := recover(); r != nil {
				n.logFailure(ctx, "メールの送信中にpanicが発生しました", m, fmt.Sprint(r))
			}
		}()

		if err := n.sender.Send(ctx, m.to, m.subject, m.body); err != nil {
			n.logFailure(ctx, "メールの送信に失敗しました", m, err.Error())
		}
	}()
}

// logFailure は、原因からメールアドレスとトークンを伏せて記録します。
// 送信基盤のエラーは、宛先や本文を含むことがあります。
func (n *AuthNotifier) logFailure(ctx context.Context, text string, m message, cause string) {
	for _, secret := range m.secrets {
		if secret != "" {
			cause = strings.ReplaceAll(cause, secret, redacted)
		}
	}

	n.logger.ErrorContext(ctx, text, "account_id", m.accountID, "error", cause)
}
