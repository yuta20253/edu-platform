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

// IsExpired は、発行から有効期間を超えているかを返します。
//
// 概要:
// 有効期間ちょうどは期限切れではありません。
//
// 引数:
//   - issuedAt: 発行日時
//   - now: 現在日時
//
// 戻り値:
//   - bool: 期限切れなら真
func (p ResetTokenValidityPeriod) IsExpired(issuedAt, now time.Time) bool {
	return now.Sub(issuedAt) > p.duration
}
