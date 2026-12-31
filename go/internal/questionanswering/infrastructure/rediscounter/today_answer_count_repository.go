// Package rediscounter は、当日の解答件数の永続化を Redis で実装します。
package rediscounter

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
)

// expireMargin は、当日の終わりからキーの有効期限までの余裕です。
const expireMargin = 5 * time.Minute

// japanStandardTime は、「当日」の基準のタイムゾーンです。
var japanStandardTime = time.FixedZone("Asia/Tokyo", 9*60*60)

type todayAnswerCountRepository struct {
	client *redis.Client
	clock  func() time.Time
}

// NewTodayAnswerCountRepository は TodayAnswerCountRepository を返します。
func NewTodayAnswerCountRepository(
	client *redis.Client, clock func() time.Time,
) repository.TodayAnswerCountRepository {
	return &todayAnswerCountRepository{client: client, clock: clock}
}

// Increment は、当日の解答件数を1加算します。
//
// 概要:
// 有効期限は、キーにまだ付いていない場合だけ設定します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - error: 失敗の内容
func (r *todayAnswerCountRepository) Increment(ctx context.Context, userID uint) error {
	now := r.clock().In(japanStandardTime)
	key := todayKey(userID, now)
	y, m, d := now.Date()
	endOfDay := time.Date(y, m, d+1, 0, 0, 0, 0, japanStandardTime).Add(-time.Nanosecond)

	_, err := r.client.Pipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.Incr(ctx, key)
		pipe.Do(ctx, "EXPIREAT", key, endOfDay.Add(expireMargin).Unix(), "NX")

		return nil
	})
	if err != nil {
		return fmt.Errorf("当日の解答件数の加算に失敗しました: %w", err)
	}

	return nil
}

// Find は、当日の解答件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - int: 当日の解答件数。キーが無ければ0
//   - error: 失敗の内容
func (r *todayAnswerCountRepository) Find(ctx context.Context, userID uint) (int, error) {
	count, err := r.client.Get(ctx, todayKey(userID, r.clock().In(japanStandardTime))).Int()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("当日の解答件数の取得に失敗しました: %w", err)
	}

	return count, nil
}

// todayKey は、利用者の、now の日付のキーを返します。
//
// 引数:
//   - userID: 利用者の識別子
//   - now: 現在の日時
//
// 戻り値:
//   - string: キー
func todayKey(userID uint, now time.Time) string {
	return fmt.Sprintf("student:today_answer_count:%d:%s", userID, now.Format(time.DateOnly))
}
