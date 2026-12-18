package service_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// fakeHasher は "hashed:" + 平文 をハッシュとみなす PasswordHasher のフェイクです。
type fakeHasher struct {
	verifyErr error
}

func (fakeHasher) Hash(raw string) (string, error) { return "hashed:" + raw, nil }

func (f fakeHasher) Verify(hash, raw string) (bool, error) {
	if f.verifyErr != nil {
		return false, f.verifyErr
	}

	return hash == "hashed:"+raw, nil
}

func newAccountWithHash(t *testing.T, hash string) *entity.Account {
	t.Helper()

	email, err := valueobject.NewEmail("user@example.com")
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}

	account, err := entity.NewAccount(entity.NewAccountInput{
		ID: 1, Email: email, PasswordHash: hash, UserRoleID: 1, JTI: "jti",
	})
	if err != nil {
		t.Fatalf("NewAccount() error = %v", err)
	}

	return account
}

func TestCredentialVerificationService_Verify(t *testing.T) {
	boom := errors.New("hasher failure")

	tests := []struct {
		name    string
		hasher  fakeHasher
		raw     string
		wantErr error
	}{
		{name: "パスワードが一致すれば成功する", raw: "secret1"},
		{name: "パスワードが不一致ならErrInvalidCredentials", raw: "other",
			wantErr: domainerrors.ErrInvalidCredentials},
		{name: "ハッシュ照合の失敗はErrInvalidCredentialsにせずそのまま返す",
			hasher: fakeHasher{verifyErr: boom}, raw: "secret1", wantErr: boom},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewCredentialVerificationService(tt.hasher)
			account := newAccountWithHash(t, "hashed:secret1")

			raw, err := valueobject.NewRawPassword(tt.raw)
			if err != nil {
				t.Fatalf("NewRawPassword() error = %v", err)
			}

			if got := svc.Verify(account, raw); !errors.Is(got, tt.wantErr) {
				t.Errorf("Verify() = %v, want %v", got, tt.wantErr)
			}
		})
	}
}
