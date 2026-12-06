package entity_test

import (
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

func TestNewPasswordResetToken(t *testing.T) {
	issuedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		digest  string
		wantErr bool
	}{
		{name: "ダイジェストがあれば生成できる", digest: "digest"},
		{name: "ダイジェストが空だとエラーになる", digest: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := entity.NewPasswordResetToken(tt.digest, issuedAt)
			if (err != nil) != tt.wantErr {
				t.Fatalf("NewPasswordResetToken() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err != nil {
				return
			}

			if got.TokenDigest != tt.digest || !got.IssuedAt.Equal(issuedAt) {
				t.Errorf("got = %+v, want digest %q issuedAt %v", got, tt.digest, issuedAt)
			}
		})
	}
}

func TestPasswordResetToken_IsValid(t *testing.T) {
	period, err := valueobject.NewResetTokenValidityPeriod(6 * time.Hour)
	if err != nil {
		t.Fatalf("NewResetTokenValidityPeriod() error = %v", err)
	}

	issuedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	token, err := entity.NewPasswordResetToken("digest", issuedAt)
	if err != nil {
		t.Fatalf("NewPasswordResetToken() error = %v", err)
	}

	tests := []struct {
		name string
		now  time.Time
		want bool
	}{
		{name: "発行直後は有効", now: issuedAt, want: true},
		{name: "6時間ちょうどは有効", now: issuedAt.Add(6 * time.Hour), want: true},
		{name: "6時間経過後は無効", now: issuedAt.Add(6*time.Hour + time.Second), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := token.IsValid(tt.now, period); got != tt.want {
				t.Errorf("IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}
