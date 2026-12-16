package entity_test

import (
	"errors"
	"testing"

	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
)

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
	t.Run("未発行での消費はErrResetTokenNotIssued", func(t *testing.T) {
		a := newTestAccount(t, false, nil)

		if a.HasResetToken() {
			t.Errorf("HasResetToken() = true, want false")
		}

		if err := a.ConsumePasswordResetToken(); !errors.Is(err, domainerrors.ErrResetTokenNotIssued) {
			t.Errorf("ConsumePasswordResetToken() error = %v, want ErrResetTokenNotIssued", err)
		}
	})

	t.Run("発行するとトークンを保持する", func(t *testing.T) {
		a := newTestAccount(t, false, nil)

		if err := a.IssuePasswordResetToken("digest", fixedNow); err != nil {
			t.Fatalf("IssuePasswordResetToken() error = %v", err)
		}

		if !a.HasResetToken() || a.ResetToken.TokenDigest != "digest" ||
			!a.ResetToken.IssuedAt.Equal(fixedNow) {
			t.Fatalf("ResetToken = %+v", a.ResetToken)
		}
	})

	t.Run("消費するとトークンが無くなる", func(t *testing.T) {
		a := newTestAccount(t, false, nil)

		if err := a.IssuePasswordResetToken("digest", fixedNow); err != nil {
			t.Fatalf("IssuePasswordResetToken() error = %v", err)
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
