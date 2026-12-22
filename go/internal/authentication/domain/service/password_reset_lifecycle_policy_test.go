package service_test

import (
	"errors"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

func TestCanConsume(t *testing.T) {
	period, err := valueobject.NewResetTokenValidityPeriod(6 * time.Hour)
	if err != nil {
		t.Fatalf("NewResetTokenValidityPeriod() error = %v", err)
	}

	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	issuedAgo := func(d time.Duration) *entity.PasswordResetToken {
		return &entity.PasswordResetToken{TokenDigest: "digest", IssuedAt: now.Add(-d)}
	}

	tests := []struct {
		name    string
		token   *entity.PasswordResetToken
		wantErr error
	}{
		{name: "未発行", wantErr: domainerrors.ErrResetTokenNotIssued},
		{name: "期限切れ", token: issuedAgo(6*time.Hour + time.Second),
			wantErr: domainerrors.ErrResetTokenExpired},
		{name: "有効", token: issuedAgo(time.Hour)},
		{name: "有効期間ちょうどは有効", token: issuedAgo(6 * time.Hour)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.PasswordResetLifecyclePolicy{}.CanConsume(tt.token, now, period)
			if !errors.Is(got, tt.wantErr) {
				t.Errorf("CanConsume() error = %v, want %v", got, tt.wantErr)
			}
		})
	}
}
