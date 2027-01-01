package application

import (
	"context"
	"time"
)

// FindStudiedDates は、利用者が学習した日本時間の暦日を返します。
//
// 概要:
// 認可は行いません。論理削除済みの学習ログは除きます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - []time.Time: 暦日の一覧
//   - error: 失敗の内容
func (s *Service) FindStudiedDates(
	ctx context.Context, userID uint,
) ([]time.Time, error) {
	return s.stats.FindStudiedDates(ctx, userID)
}
