package application

import (
	"context"
	"time"
)

// SumStudyMinutesByDate は、利用者の学習時間を日本時間の暦日ごとに合計して返します。
//
// 概要:
// 認可は行いません。期間は両端を含みます。学習ログのない日は含めません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - stats: 学習ログの集計
//   - userID: 利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - []DailyStudyMinutes: 暦日ごとの合計
//   - error: 失敗の内容
func SumStudyMinutesByDate(
	ctx context.Context, stats *StudyLogStatsStore, userID uint, from, to time.Time,
) ([]DailyStudyMinutes, error) {
	return stats.SumStudyMinutesByDate(ctx, userID, from, to)
}
