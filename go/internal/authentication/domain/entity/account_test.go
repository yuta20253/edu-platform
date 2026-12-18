package entity_test

import (
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

var fixedNow = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func mustEmail(t *testing.T) valueobject.Email {
	t.Helper()

	email, err := valueobject.NewEmail("user@example.com")
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}

	return email
}

// newTestAccount は指定の招待状態・有効化日時のAccountを作ります。
func newTestAccount(
	t *testing.T,
	passwordResetRequired bool,
	activatedAt *time.Time,
) *entity.Account {
	t.Helper()

	account, err := entity.NewAccount(entity.NewAccountInput{
		ID: 1, Email: mustEmail(t), PasswordHash: "hash", UserRoleID: 2, JTI: "jti-1",
		PasswordResetRequired: passwordResetRequired, ActivatedAt: activatedAt,
	})
	if err != nil {
		t.Fatalf("NewAccount() error = %v", err)
	}

	return account
}

func TestNewAccount(t *testing.T) {
	activatedAt := fixedNow

	tests := []struct {
		name                  string
		passwordHash          string
		userRoleID            uint
		passwordResetRequired bool
		activatedAt           *time.Time
		wantErr               bool
	}{
		{name: "不変条件を満たせば生成できる", passwordHash: "hash", userRoleID: 1},
		{name: "仮登録状態（招待待ちで未有効化）でも生成できる", passwordHash: "hash", userRoleID: 1,
			passwordResetRequired: true},
		{name: "有効化済み（招待完了）でも生成できる", passwordHash: "hash", userRoleID: 1,
			activatedAt: &activatedAt},
		{name: "パスワードハッシュが空だとエラー", passwordHash: "", userRoleID: 1, wantErr: true},
		{name: "ロールIDが0だとエラー", passwordHash: "hash", userRoleID: 0, wantErr: true},
		{name: "招待待ちかつ有効化済みはエラー", passwordHash: "hash", userRoleID: 1,
			passwordResetRequired: true, activatedAt: &activatedAt, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := entity.NewAccount(entity.NewAccountInput{
				ID: 7, Email: mustEmail(t), PasswordHash: tt.passwordHash, UserRoleID: tt.userRoleID,
				JTI: "jti", PasswordResetRequired: tt.passwordResetRequired,
				ActivatedAt: tt.activatedAt,
			})
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewAccount() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err != nil {
				return
			}

			if got.ID != 7 || got.PasswordHash != tt.passwordHash || got.UserRoleID != tt.userRoleID ||
				got.JTI != "jti" || got.PasswordResetRequired != tt.passwordResetRequired {
				t.Errorf("got = %+v", got)
			}
		})
	}
}

func TestAccount_IsProvisional(t *testing.T) {
	activatedAt := fixedNow

	tests := []struct {
		name                  string
		passwordResetRequired bool
		activatedAt           *time.Time
		want                  bool
	}{
		{name: "招待待ちかつ未有効化は仮登録", passwordResetRequired: true, want: true},
		{name: "招待完了かつ未有効化は仮登録ではない（自己登録）", want: false},
		{name: "招待完了かつ有効化済みは仮登録ではない", activatedAt: &activatedAt, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestAccount(t, tt.passwordResetRequired, tt.activatedAt)

			if got := a.IsProvisional(); got != tt.want {
				t.Errorf("IsProvisional() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAccount_IsInvitationPending(t *testing.T) {
	tests := []struct {
		name                  string
		passwordResetRequired bool
	}{
		{name: "PasswordResetRequiredが真なら招待待ち", passwordResetRequired: true},
		{name: "PasswordResetRequiredが偽なら招待待ちではない", passwordResetRequired: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestAccount(t, tt.passwordResetRequired, nil)

			if got := a.IsInvitationPending(); got != tt.passwordResetRequired {
				t.Errorf("IsInvitationPending() = %v, want %v", got, tt.passwordResetRequired)
			}
		})
	}
}

func TestAccount_IsDeleted(t *testing.T) {
	deletedAt := fixedNow

	tests := []struct {
		name      string
		deletedAt *time.Time
		want      bool
	}{
		{name: "DeletedAtがあれば退会済み", deletedAt: &deletedAt, want: true},
		{name: "DeletedAtがnilなら退会済みではない", deletedAt: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestAccount(t, false, nil)
			a.DeletedAt = tt.deletedAt

			if got := a.IsDeleted(); got != tt.want {
				t.Errorf("IsDeleted() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewAccount_RejectsZeroValueEmail(t *testing.T) {
	// valueobject.Email{} は NewEmail では作れない（フィクスチャやマッパーの入れ忘れで生じる）
	_, err := entity.NewAccount(entity.NewAccountInput{
		ID: 1, PasswordHash: "hash", UserRoleID: 1, JTI: "jti",
	})
	if err == nil {
		t.Fatal("NewAccount() error = nil, want メールアドレスが空のためのエラー")
	}
}
