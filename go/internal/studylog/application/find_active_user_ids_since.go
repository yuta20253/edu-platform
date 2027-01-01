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
//   - since: 起点の時刻。ちょうどの時刻を含む
//
// 戻り値:
//   - []uint: 利用者の識別子
//   - error: 失敗の内容
func (s *Service) FindActiveUserIDsSince(
	ctx context.Context, since time.Time,
) ([]uint, error) {
	return s.stats.FindActiveUserIDsSince(ctx, since)
}
