package application

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/jobqueue"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// invitationFixture は招待メールのテストで使うユーザーです。
type invitationFixture struct {
	pending     uint // 招待待ちの教員
	completed   uint // 招待待ちでない教員（管理者経路）
	deactivated uint // 無効化済みの教員
}

func setupInvitationFixture(t *testing.T) (*gorm.DB, testDeps, invitationFixture) {
	t.Helper()

	db, refs := setupTestDB(t)
	f := invitationFixture{
		pending: mustInsertUser(t, db, userSeed{email: "pending@example.com",
			roleID: refs.roleIDs[2], highSchoolID: ptr(refs.highSchoolA), pending: true}),
		completed: mustInsertUser(t, db, userSeed{email: "completed@example.com",
			roleID: refs.roleIDs[2], highSchoolID: ptr(refs.highSchoolA)}),
		deactivated: mustInsertUser(t, db, userSeed{email: "old@example.com",
			roleID: refs.roleIDs[2], highSchoolID: ptr(refs.highSchoolA), pending: true, deactivated: true}),
	}

	return db, newTestService(db, refs), f
}

func TestService_RequestInvitationEmail_Guard(t *testing.T) {
	_, d, f := setupInvitationFixture(t)

	tests := []struct {
		name    string
		userID  uint
		mode    DeliveryMode
		wantErr error
	}{
		{"userIDが0はエラー", 0, DeliveryImmediate, ErrUserIDRequired},
		{"modeが未指定はエラー", f.pending, DeliveryMode(0), ErrDeliveryModeRequired},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := d.svc.RequestInvitationEmail(t.Context(), tt.userID, tt.mode)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("RequestInvitationEmail() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

type immediateCase struct {
	name       string
	userID     func(f invitationFixture) uint
	tokenErr   error
	mailErr    error
	want       InvitationResult
	wantErr    error // InvitationFailed のときに返る失敗の原因。nil なら error は nil
	wantSentTo string
}

var errDeliveryFail = errors.New("failed")

func immediateCases() []immediateCase {
	return []immediateCase{
		{name: "送信に成功するとInvitationSent", userID: func(f invitationFixture) uint { return f.pending },
			want: InvitationSent, wantSentTo: "pending@example.com"},
		{name: "招待待ちでない教員にも送信する", userID: func(f invitationFixture) uint { return f.completed },
			want: InvitationSent, wantSentTo: "completed@example.com"},
		{name: "トークン発行の失敗はInvitationFailed", userID: func(f invitationFixture) uint { return f.pending },
			tokenErr: errDeliveryFail, want: InvitationFailed, wantErr: errDeliveryFail},
		{name: "メール送信の失敗はInvitationFailed", userID: func(f invitationFixture) uint { return f.pending },
			mailErr: errDeliveryFail, want: InvitationFailed, wantErr: errDeliveryFail},
		{name: "存在しないユーザーはInvitationSkipped", userID: func(invitationFixture) uint { return 99999999 },
			want: InvitationSkipped},
		{name: "無効化済みのユーザーはInvitationSkipped",
			userID: func(f invitationFixture) uint { return f.deactivated }, want: InvitationSkipped},
	}
}

func TestService_RequestInvitationEmail_Immediate(t *testing.T) {
	for _, tt := range immediateCases() {
		t.Run(tt.name, func(t *testing.T) {
			_, d, f := setupInvitationFixture(t)
			d.tokenIssuer.err = tt.tokenErr
			d.mailer.err = tt.mailErr

			got, err := d.svc.RequestInvitationEmail(t.Context(), tt.userID(f), DeliveryImmediate)
			if got != tt.want {
				t.Fatalf("RequestInvitationEmail() = %v, %v, want %v", got, err, tt.want)
			}

			// 送信失敗は原因の error を添えて返す。成功・送信対象外は error を返さない
			if (tt.wantErr == nil && err != nil) || (tt.wantErr != nil && !errors.Is(err, tt.wantErr)) {
				t.Fatalf("RequestInvitationEmail() error = %v, want %v", err, tt.wantErr)
			}

			var want []sentMail
			if tt.wantSentTo != "" {
				want = []sentMail{{to: tt.wantSentTo, token: "raw-token"}}
			}

			if !reflect.DeepEqual(d.mailer.sent, want) {
				t.Errorf("送信したメール = %+v, want %+v", d.mailer.sent, want)
			}

			if tt.want == InvitationSkipped && len(d.tokenIssuer.issued) != 0 {
				t.Errorf("トークンを発行しました: %v, want 発行しない", d.tokenIssuer.issued)
			}
		})
	}
}

func TestService_RequestInvitationEmail_Enqueue(t *testing.T) {
	db, d, f := setupInvitationFixture(t)

	if _, err := d.svc.RequestInvitationEmail(t.Context(), f.completed, DeliveryEnqueue); err != nil {
		t.Fatalf("RequestInvitationEmail() error = %v, want nil", err)
	}

	payloads := invitationJobPayloads(t, db)
	if len(payloads) != 1 || payloads[0] != fmt.Sprintf(`{"user_id":%d}`, f.completed) {
		t.Errorf("jobs = %v, want 送信依頼1件", payloads)
	}

	if len(d.mailer.sent) != 0 || len(d.tokenIssuer.issued) != 0 {
		t.Errorf("登録方式でその場で送信しました: mails=%v tokens=%v", d.mailer.sent, d.tokenIssuer.issued)
	}
}

func TestService_RequestInvitationEmail_EnqueueRollback(t *testing.T) {
	db, d, f := setupInvitationFixture(t)
	errBoom := errors.New("boom")

	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, _ *gorm.DB) error {
		if _, err := d.svc.RequestInvitationEmail(ctx, f.pending, DeliveryEnqueue); err != nil {
			return err
		}

		return errBoom
	})
	if !errors.Is(err, errBoom) {
		t.Fatalf("RunInTx() error = %v, want %v", err, errBoom)
	}

	if p := invitationJobPayloads(t, db); len(p) != 0 {
		t.Errorf("jobs = %v, want なし（ロールバックで依頼も取り消される）", p)
	}
}

type handleJobCase struct {
	name          string
	payload       func(f invitationFixture) string
	tokenErr      error
	wantErr       bool
	wantPermanent bool // 再試行しない失敗（jobqueue.Permanent）として返すか
	wantSent      int
}

func handleJobCases() []handleJobCase {
	userPayload := func(id func(f invitationFixture) uint) func(f invitationFixture) string {
		return func(f invitationFixture) string { return fmt.Sprintf(`{"user_id":%d}`, id(f)) }
	}
	pending := func(f invitationFixture) uint { return f.pending }

	return []handleJobCase{
		{name: "送信成功は完了（nil）", payload: userPayload(pending), wantSent: 1},
		{name: "送信対象外は完了（nil。再試行しない）",
			payload: userPayload(func(f invitationFixture) uint { return f.deactivated })},
		{name: "送信失敗はエラー（Permanentではなく再試行する）", payload: userPayload(pending),
			tokenErr: errors.New("failed"), wantErr: true},
		{name: "payloadが復号できなければPermanentのエラー",
			payload: func(invitationFixture) string { return `{` }, wantErr: true, wantPermanent: true},
		{name: "user_idが無ければPermanentのエラー",
			payload: func(invitationFixture) string { return `{}` }, wantErr: true, wantPermanent: true},
		{name: "user_idが0ならPermanentのエラー",
			payload: func(invitationFixture) string { return `{"user_id":0}` }, wantErr: true,
			wantPermanent: true},
	}
}

func TestService_HandleInvitationEmailJob(t *testing.T) {
	for _, tt := range handleJobCases() {
		t.Run(tt.name, func(t *testing.T) {
			_, d, f := setupInvitationFixture(t)
			d.tokenIssuer.err = tt.tokenErr

			err := d.svc.HandleInvitationEmailJob(t.Context(), []byte(tt.payload(f)))
			if (err != nil) != tt.wantErr {
				t.Errorf("HandleInvitationEmailJob() error = %v, wantErr %v", err, tt.wantErr)
			}

			if got := errors.Is(err, jobqueue.ErrPermanent); got != tt.wantPermanent {
				t.Errorf("errors.Is(err, jobqueue.ErrPermanent) = %v, want %v (err=%v)",
					got, tt.wantPermanent, err)
			}

			if len(d.mailer.sent) != tt.wantSent {
				t.Errorf("送信件数 = %d, want %d", len(d.mailer.sent), tt.wantSent)
			}
		})
	}
}

func TestService_RequestInvitationEmail_InternalError(t *testing.T) {
	t.Run("jobsへの登録に失敗すると内部エラー", func(t *testing.T) {
		db, d, f := setupInvitationFixture(t)
		d = withFailingPublisher(db, d)

		_, err := d.svc.RequestInvitationEmail(t.Context(), f.pending, DeliveryEnqueue)
		assertInternalError(t, err)
	})

	t.Run("即時方式でユーザーの取得に失敗すると内部エラー", func(t *testing.T) {
		_, d, f := setupInvitationFixture(t)

		got, err := d.svc.RequestInvitationEmail(canceledContext(t), f.pending, DeliveryImmediate)
		assertInternalError(t, err)

		if got != 0 {
			t.Errorf("result = %v, want 0（結果なし）", got)
		}
	})
}

func TestService_HandleInvitationEmailJob_DBError(t *testing.T) {
	_, d, f := setupInvitationFixture(t)

	// ユーザーの取得自体の失敗はエラーとして返し、ワーカーの再試行に任せる
	payload := fmt.Appendf(nil, `{"user_id":%d}`, f.pending)

	err := d.svc.HandleInvitationEmailJob(canceledContext(t), payload)
	assertInternalError(t, err)

	if len(d.tokenIssuer.issued) != 0 || len(d.mailer.sent) != 0 {
		t.Errorf("トークン発行・送信が行われました: tokens=%v mails=%v", d.tokenIssuer.issued, d.mailer.sent)
	}
}
