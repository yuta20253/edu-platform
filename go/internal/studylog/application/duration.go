package application

import "time"

// Duration は、学習の所要時間（分）です。
type Duration int

// NewDuration は、開始から終了までの所要時間を返します。
//
// 概要:
// 1分に満たない端数は切り捨てます。
//
// 引数:
//   - startedAt: 開始時刻
//   - endedAt: 終了時刻
//
// 戻り値:
//   - Duration: 所要時間
func NewDuration(startedAt, endedAt time.Time) Duration {
	return Duration(endedAt.Sub(startedAt) / time.Minute)
}

// Minutes は、所要時間を分で返します。
//
// 戻り値:
//   - int: 分
func (d Duration) Minutes() int {
	return int(d)
}
