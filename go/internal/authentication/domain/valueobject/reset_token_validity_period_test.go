package valueobject_test

import (
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

func TestNewResetTokenValidityPeriod(t *testing.T) {
	tests := []struct {
		name    string
		d       time.Duration
		wantErr bool
	}{
		{name: "正の時間なら生成できる", d: 6 * time.Hour},
		{name: "0はエラーになる", d: 0, wantErr: true},
		{name: "負の時間はエラーになる", d: -time.Hour, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := valueobject.NewResetTokenValidityPeriod(tt.d)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewResetTokenValidityPeriod(%v) error = %v, wantErr %v", tt.d, err, tt.wantErr)
			}
		})
	}
}

func TestResetTokenValidityPeriod_IsExpired(t *testing.T) {
	period, err := valueobject.NewResetTokenValidityPeriod(6 * time.Hour)
	if err != nil {
		t.Fatalf("NewResetTokenValidityPeriod() error = %v", err)
	}

	issuedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		now  time.Time
		want bool
	}{
		{name: "発行直後は期限切れではない", now: issuedAt, want: false},
		{name: "6時間未満は期限切れではない", now: issuedAt.Add(6*time.Hour - time.Nanosecond), want: false},
		{name: "6時間ちょうどは期限切れではない", now: issuedAt.Add(6 * time.Hour), want: false},
		{name: "6時間を1ナノ秒超えると期限切れ", now: issuedAt.Add(6*time.Hour + time.Nanosecond), want: true},
		{name: "6時間を大きく超えると期限切れ", now: issuedAt.Add(24 * time.Hour), want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := period.IsExpired(issuedAt, tt.now); got != tt.want {
				t.Errorf("IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}
