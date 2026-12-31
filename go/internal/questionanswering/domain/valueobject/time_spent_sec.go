package valueobject

import "github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"

// maxTimeSpentSec は、解答時間の上限（1時間）です。
const maxTimeSpentSec = 3600

// TimeSpentSec は、解答にかかった秒数です。ゼロ値は未指定を表します。
type TimeSpentSec struct {
	value *int
}

// NewTimeSpentSec は TimeSpentSec を返します。nil は未指定として受け付けます。
// 範囲外は domain.ErrInvalidTimeSpentSec に一致するエラーです。
func NewTimeSpentSec(raw *int) (TimeSpentSec, error) {
	if raw == nil {
		return TimeSpentSec{}, nil
	}
	if *raw < 0 {
		return TimeSpentSec{}, domain.ErrTimeSpentSecNegative
	}
	if *raw > maxTimeSpentSec {
		return TimeSpentSec{}, domain.ErrTimeSpentSecTooLarge
	}

	return TimeSpentSec{value: new(*raw)}, nil
}

// Value は、秒数を返します。
//
// 戻り値:
//   - *int: 秒数。未指定なら nil
func (t TimeSpentSec) Value() *int {
	if t.value == nil {
		return nil
	}

	return new(*t.value)
}

// IsZero は、未指定かを返します。
//
// 戻り値:
//   - bool: 未指定なら真
func (t TimeSpentSec) IsZero() bool { return t.value == nil }
