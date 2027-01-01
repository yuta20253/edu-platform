package application

import (
	"context"
	"time"
)

// FindActiveUserIDsAndSumStudyMinutesInPeriod は、期間内に学習した利用者と、学習時間の合計を返します。
//
// 概要:
// 認可は行いません。userIDs の利用者だけを対象にします。期間は両端を含みます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - stats: 学習ログの集計
//   - userIDs: 対象の利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - []uint: 学習記録のある利用者の識別子
//   - int: 学習時間の合計（分）
//   - error: 失敗の内容
func FindActiveUserIDsAndSumStudyMinutesInPeriod(
	ctx context.Context, stats *StudyLogStatsStore, userIDs []uint, from, to time.Time,
) ([]uint, int, error) {
	return stats.FindActiveUserIDsAndSumStudyMinutesInPeriod(ctx, userIDs, from, to)
}
