// Package mail は authentication Context のメール通知の組み立てと、送信の委譲先（Sender）を提供します。
package mail

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"sync"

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
	// Send は、メールを1通送ります。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - to: 宛先
	//   - subject: 件名
	//   - body: 本文
	//
	// 戻り値:
	//   - error: 失敗の内容
	Send(ctx context.Context, to, subject, body string) error
}

// NopSender は何も送らない Sender です。
type NopSender struct{}

// Send は、何もせず nil を返します。
//
// 戻り値:
//   - error: 常に nil
func (NopSender) Send(context.Context, string, string, string) error { return nil }

// 送信のワーカー数とキューの大きさの既定値です。
const (
	defaultWorkers   = 4
	defaultQueueSize = 64
)

// AuthNotifier は認証のメールを組み立て、Sender へ送信を委ねます。
// 送信はベストエフォートで、リクエストとは別の、数を絞ったワーカーで行います。
// キューが満杯のときと、Shutdown の後は、送らずに記録します。
// 終了時は Shutdown を呼び、送信中とキュー内のメールを待ちます。
type AuthNotifier struct {
	frontendURL string
	sender      Sender
	logger      *slog.Logger
	workers     int
	queue       chan message

	mu      sync.Mutex
	started bool
	closed  bool
	wg      sync.WaitGroup
}

// Option は AuthNotifier の設定です。
type Option func(*AuthNotifier)

// WithWorkers は、同時に送るワーカーの数と、送信待ちのキューの大きさを指定します。
//
// 概要:
// 1未満の値は既定値のままにします。
//
// 引数:
//   - workers: ワーカーの数
//   - queueSize: キューの大きさ
//
// 戻り値:
//   - Option: AuthNotifier の設定
func WithWorkers(workers, queueSize int) Option {
	return func(n *AuthNotifier) {
		if workers > 0 {
			n.workers = workers
		}

		if queueSize > 0 {
			n.queue = make(chan message, queueSize)
		}
	}
}

// NewAuthNotifier は AuthNotifier を返します。frontendURL はリンクの基点です。
func NewAuthNotifier(
	frontendURL string,
	sender Sender,
	logger *slog.Logger,
	opts ...Option,
) *AuthNotifier {
	n := &AuthNotifier{
		frontendURL: frontendURL, sender: sender, logger: logger,
		workers: defaultWorkers, queue: make(chan message, defaultQueueSize),
	}

	for _, opt := range opts {
		opt(n)
	}

	return n
}

// message は、送信する1通と、ログに出してはいけない値です。
type message struct {
	accountID         uint
	to, subject, body string
	secrets           []string
}

// NotifyPasswordResetRequested は、パスワード再設定のメールを送ります。
//
// 概要:
// 送信の失敗は記録だけして、常に nil を返します。
//
// 引数:
//   - mail: 通知の内容
//
// 戻り値:
//   - error: 常に nil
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
//
// 概要:
// 送信の失敗は記録だけして、常に nil を返します。
//
// 引数:
//   - mail: 通知の内容
//
// 戻り値:
//   - error: 常に nil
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

// send は、m を送信のキューに入れます。
//
// 概要:
// リクエストを待たせないため、キューが満杯のときは、送らずに記録します。
//
// 引数:
//   - m: 送るメール
func (n *AuthNotifier) send(m message) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if n.closed {
		n.logFailure(context.Background(), "終了処理の後のため、メールを送信しませんでした", m, "shutdown")

		return
	}

	n.startWorkers()

	select {
	case n.queue <- m:
	default:
		n.logFailure(context.Background(), "送信のキューが満杯のため、メールを送信しませんでした", m, "queue full")
	}
}

// startWorkers は、初回の送信でワーカーを起こします。n.mu を持った状態で呼びます。
func (n *AuthNotifier) startWorkers() {
	if n.started {
		return
	}

	n.started = true

	n.wg.Add(n.workers)

	for range n.workers {
		go func() {
			defer n.wg.Done()

			for m := range n.queue {
				n.deliver(m)
			}
		}()
	}
}

// Shutdown は、新しい送信を受け付けなくし、送信中とキュー内のメールが終わるまで待ちます。
//
// 引数:
//   - ctx: 待つ期限を持つコンテキスト
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ctx の理由を含むエラー: 完了の前に ctx が終わった（残りのメールは送られない場合がある）
func (n *AuthNotifier) Shutdown(ctx context.Context) error {
	n.mu.Lock()
	if !n.closed {
		n.closed = true
		close(n.queue)
	}
	n.mu.Unlock()

	done := make(chan struct{})

	go func() {
		n.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("メールの送信の完了を待てませんでした: %w", ctx.Err())
	}
}

// deliver は、m を送ります。
//
// 概要:
// 送信はリクエストが終わった後も続けるため、リクエストの ctx は引き継ぎません。
//
// 引数:
//   - m: 送るメール
func (n *AuthNotifier) deliver(m message) {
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
}

// logFailure は、原因からメールアドレスとトークンを伏せて記録します。
//
// 概要:
// 送信基盤のエラーは、宛先や本文を含むことがあります。
//
// 引数:
//   - ctx: ログに使うコンテキスト
//   - text: ログの文言
//   - m: 失敗したメール
//   - cause: 原因
func (n *AuthNotifier) logFailure(ctx context.Context, text string, m message, cause string) {
	for _, secret := range m.secrets {
		if secret != "" {
			cause = strings.ReplaceAll(cause, secret, redacted)
		}
	}

	n.logger.ErrorContext(ctx, text, "account_id", m.accountID, "error", cause)
}
