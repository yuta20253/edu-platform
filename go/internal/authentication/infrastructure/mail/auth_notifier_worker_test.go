package mail_test

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/mail"
)

// gateSender は、release が閉じられるまで Send を止める mail.Sender の偽物です。
type gateSender struct {
	started  chan string
	release  chan struct{}
	inFlight atomic.Int32
	maxSeen  atomic.Int32
	done     atomic.Int32
}

func newGateSender() *gateSender {
	return &gateSender{started: make(chan string, 16), release: make(chan struct{})}
}

func (s *gateSender) Send(_ context.Context, to, _, _ string) error {
	now := s.inFlight.Add(1)
	defer s.inFlight.Add(-1)

	for {
		seen := s.maxSeen.Load()
		if now <= seen || s.maxSeen.CompareAndSwap(seen, now) {
			break
		}
	}

	s.started <- to

	<-s.release
	s.done.Add(1)

	return nil
}

func newWorkerNotifier(
	sender mail.Sender,
	workers, queue int,
) (*mail.AuthNotifier, chanWriter) {
	logs := make(chanWriter, 16)
	logger := slog.New(slog.NewTextHandler(logs, nil))

	return mail.NewAuthNotifier(frontendURL, sender, logger, mail.WithWorkers(workers, queue)), logs
}

func TestAuthNotifierWorkers(t *testing.T) {
	t.Run("同時に送る数はワーカー数まで", testBoundedConcurrency)
	t.Run("キューが満杯なら捨てて記録する", testQueueOverflow)
	t.Run("Shutdownは送信中とキュー内の送信を待つ", testShutdownDrains)
	t.Run("Shutdownはctxの期限で諦める", testShutdownTimeout)
	t.Run("Shutdown後の送信は捨てて記録する", testSendAfterShutdown)
}

func testBoundedConcurrency(t *testing.T) {
	sender := newGateSender()
	notifier, _ := newWorkerNotifier(sender, 2, 8)

	for range 5 {
		_ = notifier.NotifyPasswordResetRequested(context.Background(), resetMail())
	}

	receive(t, sender.started)
	receive(t, sender.started)

	// 3通目以降は、ワーカーが空くまで始まらない
	select {
	case <-sender.started:
		t.Fatal("ワーカー数（2）を超えて同時に送信が始まった")
	case <-time.After(100 * time.Millisecond):
	}

	close(sender.release)

	if err := notifier.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	if got := sender.maxSeen.Load(); got != 2 {
		t.Errorf("同時に送信した最大数 = %d, want 2", got)
	}

	if got := sender.done.Load(); got != 5 {
		t.Errorf("送信した数 = %d, want 5", got)
	}
}

func testQueueOverflow(t *testing.T) {
	sender := newGateSender()
	notifier, logs := newWorkerNotifier(sender, 1, 1)

	// 1通目はワーカーが受け取り、2通目はキューに入り、3通目は溢れる
	_ = notifier.NotifyPasswordResetRequested(context.Background(), resetMail())
	receive(t, sender.started)

	_ = notifier.NotifyPasswordResetRequested(context.Background(), resetMail())

	if err := notifier.NotifyPasswordResetRequested(context.Background(), resetMail()); err != nil {
		t.Fatalf("NotifyPasswordResetRequested() error = %v, want nil（依頼を失敗させない）", err)
	}

	logged := receive(t, logs)
	if !strings.Contains(logged, "level=ERROR") || !strings.Contains(logged, "キュー") {
		t.Errorf("ログ = %q, want キューの溢れを記録", logged)
	}

	requireNoSecrets(t, logged)

	close(sender.release)

	if err := notifier.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	if got := sender.done.Load(); got != 2 {
		t.Errorf("送信した数 = %d, want 2（溢れた1通は送らない）", got)
	}
}

func testShutdownDrains(t *testing.T) {
	sender := newGateSender()
	notifier, _ := newWorkerNotifier(sender, 1, 4)

	for range 3 {
		_ = notifier.NotifyPasswordResetRequested(context.Background(), resetMail())
	}

	receive(t, sender.started)

	result := make(chan error, 1)

	go func() { result <- notifier.Shutdown(context.Background()) }()

	select {
	case err := <-result:
		t.Fatalf("送信が終わる前に Shutdown が返った: %v", err)
	case <-time.After(100 * time.Millisecond):
	}

	close(sender.release)

	if err := receive(t, result); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	if got := sender.done.Load(); got != 3 {
		t.Errorf("送信した数 = %d, want 3", got)
	}
}

func testShutdownTimeout(t *testing.T) {
	sender := newGateSender()
	notifier, _ := newWorkerNotifier(sender, 1, 1)

	_ = notifier.NotifyPasswordResetRequested(context.Background(), resetMail())
	receive(t, sender.started)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := notifier.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Shutdown() error = %v, want context.DeadlineExceeded", err)
	}

	close(sender.release)
}

func testSendAfterShutdown(t *testing.T) {
	sender := &chanSender{}
	notifier, logs := newNotifier(sender)

	if err := notifier.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown() error = %v", err)
	}

	if err := notifier.NotifyPasswordResetRequested(context.Background(), resetMail()); err != nil {
		t.Fatalf("NotifyPasswordResetRequested() error = %v, want nil", err)
	}

	logged := receive(t, logs)
	if !strings.Contains(logged, "level=ERROR") || !strings.Contains(logged, "終了") {
		t.Errorf("ログ = %q, want 終了後の送信を記録", logged)
	}

	requireNoSecrets(t, logged)

	select {
	case got := <-sender.sent:
		t.Errorf("終了後に送信された: %+v", got)
	case <-time.After(100 * time.Millisecond):
	}
}
