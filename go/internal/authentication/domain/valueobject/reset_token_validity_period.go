package valueobject

import (
	"errors"
	"time"
)

// ResetTokenValidityPeriod はパスワードリセットトークンの有効期間です。
type ResetTokenValidityPeriod struct {
	duration time.Duration
}

// NewResetTokenValidityPeriod は正の時間であることを検証して生成します。
func NewResetTokenValidityPeriod(d time.Duration) (ResetTokenValidityPeriod, error) {
	if d <= 0 {
		return ResetTokenValidityPeriod{}, errors.New("有効期間は正の時間で指定してください")
	}

	return ResetTokenValidityPeriod{duration: d}, nil
}

// IsExpired は発行から有効期間を超えているかを返します。有効期間ちょうどは期限切れではありません。
func (p ResetTokenValidityPeriod) IsExpired(issuedAt, now time.Time) bool {
	return now.Sub(issuedAt) > p.duration
}
