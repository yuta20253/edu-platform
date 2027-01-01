package application

import (
	"context"
	"time"
)

// FindActiveUserIDsSince は、since 以降に学習を開始した利用者を返します。
//
// 概要:
// 認可は行いません。論理削除済みの学習ログは除きます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - stats: 学習ログの集計
//   - since: 起点の時刻。ちょうどの時刻を含む
//
// 戻り値:
//   - []uint: 利用者の識別子
//   - error: 失敗の内容
func FindActiveUserIDsSince(
	ctx context.Context, stats *StudyLogStatsStore, since time.Time,
) ([]uint, error) {
	return stats.FindActiveUserIDsSince(ctx, since)
}
