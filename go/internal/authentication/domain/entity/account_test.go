package entity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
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

	account, err := entity.NewAccount(1, mustEmail(t), "hash", 2, "jti-1", nil, nil, nil,
		passwordResetRequired, activatedAt, nil)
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
			got, err := entity.NewAccount(7, mustEmail(t), tt.passwordHash, tt.userRoleID, "jti",
				nil, nil, nil, tt.passwordResetRequired, tt.activatedAt, nil)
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

func TestAccount_Activate(t *testing.T) {
	tests := []struct {
		name                  string
		passwordResetRequired bool
		wantErr               error
	}{
		{name: "仮登録状態から有効化できる", passwordResetRequired: true},
		{name: "既に有効化済み（招待完了）ならエラー", passwordResetRequired: false,
			wantErr: domainerrors.ErrProvisionalAccountAlreadyActivated},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestAccount(t, tt.passwordResetRequired, nil)

			err := a.Activate(fixedNow)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Activate() error = %v, want %v", err, tt.wantErr)
			}

			if err != nil {
				return
			}

			if a.ActivatedAt == nil || !a.ActivatedAt.Equal(fixedNow) {
				t.Errorf("ActivatedAt = %v, want %v", a.ActivatedAt, fixedNow)
			}

			if a.PasswordResetRequired || a.IsProvisional() {
				t.Errorf("有効化後に仮登録・招待待ちのまま: %+v", a)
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

func TestAccount_CompleteInvitation(t *testing.T) {
	tests := []struct {
		name         string
		roleName     string
		pendingStart bool
		wantPending  bool
		wantErr      bool
	}{
		{name: "teacherは招待待ちが解消される", roleName: "teacher", pendingStart: true},
		{name: "studentは招待待ちが解消される", roleName: "student", pendingStart: true},
		{name: "adminは招待待ちのまま変わらない", roleName: "admin", pendingStart: true,
			wantPending: true},
		{name: "既に招待完了のteacherは偽のまま", roleName: "teacher", pendingStart: false},
		{name: "roleNameが空だとエラー", roleName: "", pendingStart: true, wantPending: true,
			wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestAccount(t, tt.pendingStart, nil)

			err := a.CompleteInvitation(tt.roleName)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CompleteInvitation() error = %v, wantErr %v", err, tt.wantErr)
			}

			if a.PasswordResetRequired != tt.wantPending {
				t.Errorf("PasswordResetRequired = %v, want %v", a.PasswordResetRequired, tt.wantPending)
			}

			if a.ActivatedAt != nil {
				t.Errorf("ActivatedAt = %v, want nil（変更されない）", a.ActivatedAt)
			}
		})
	}
}

func TestAccount_RotateJTI(t *testing.T) {
	tests := []struct {
		name    string
		newJTI  string
		wantJTI string
		wantErr bool
	}{
		{name: "新しいjtiに更新される", newJTI: "jti-2", wantJTI: "jti-2"},
		{name: "空のjtiはエラーで更新されない", newJTI: "", wantJTI: "jti-1", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestAccount(t, false, nil)

			err := a.RotateJTI(tt.newJTI)
			if (err != nil) != tt.wantErr {
				t.Fatalf("RotateJTI() error = %v, wantErr %v", err, tt.wantErr)
			}

			if a.JTI != tt.wantJTI {
				t.Errorf("JTI = %q, want %q", a.JTI, tt.wantJTI)
			}
		})
	}
}

func TestAccount_UpdatePasswordHash(t *testing.T) {
	tests := []struct {
		name     string
		newHash  string
		wantHash string
		wantErr  bool
	}{
		{name: "新しいハッシュに更新される", newHash: "hash-2", wantHash: "hash-2"},
		{name: "空のハッシュはエラーで更新されない", newHash: "", wantHash: "hash", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := newTestAccount(t, false, nil)

			err := a.UpdatePasswordHash(tt.newHash)
			if (err != nil) != tt.wantErr {
				t.Fatalf("UpdatePasswordHash() error = %v, wantErr %v", err, tt.wantErr)
			}

			if a.PasswordHash != tt.wantHash {
				t.Errorf("PasswordHash = %q, want %q", a.PasswordHash, tt.wantHash)
			}
		})
	}
}

func TestAccount_ResetToken(t *testing.T) {
	t.Run("発行前はHasResetTokenが偽で、消費はErrResetTokenNotIssued", func(t *testing.T) {
		a := newTestAccount(t, false, nil)

		if a.HasResetToken() {
			t.Errorf("HasResetToken() = true, want false")
		}

		if err := a.ConsumePasswordResetToken(); !errors.Is(err, domainerrors.ErrResetTokenNotIssued) {
			t.Errorf("ConsumePasswordResetToken() error = %v, want ErrResetTokenNotIssued", err)
		}
	})

	t.Run("発行するとダイジェストと発行日時を保持し、消費するとnilに戻る", func(t *testing.T) {
		a := newTestAccount(t, false, nil)

		if err := a.IssuePasswordResetToken("digest", fixedNow); err != nil {
			t.Fatalf("IssuePasswordResetToken() error = %v", err)
		}

		if !a.HasResetToken() || a.ResetToken.TokenDigest != "digest" ||
			!a.ResetToken.IssuedAt.Equal(fixedNow) {
			t.Fatalf("ResetToken = %+v", a.ResetToken)
		}

		if err := a.ConsumePasswordResetToken(); err != nil {
			t.Fatalf("ConsumePasswordResetToken() error = %v", err)
		}

		if a.HasResetToken() || a.ResetToken != nil {
			t.Errorf("消費後もトークンが残っている: %+v", a.ResetToken)
		}
	})

	t.Run("ダイジェストが空の発行はエラーでトークンを持たない", func(t *testing.T) {
		a := newTestAccount(t, false, nil)

		if err := a.IssuePasswordResetToken("", fixedNow); err == nil {
			t.Errorf("IssuePasswordResetToken() error = nil, want error")
		}

		if a.HasResetToken() {
			t.Errorf("HasResetToken() = true, want false")
		}
	})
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
