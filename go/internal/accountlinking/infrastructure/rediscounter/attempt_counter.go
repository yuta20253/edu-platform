// Package rediscounter は、アカウント連携の試行回数の数え上げを Redis で実装します。
package rediscounter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/domain/repository"
)

const (
	// window は、回数を数える固定の時間枠の長さです。
	window = 10 * time.Minute
	// expireMargin は、枠の終わりからキーの有効期限までの余裕です。
	expireMargin = time.Minute
)

type attemptCounter struct {
	client *redis.Client
	clock  func() time.Time
}

// NewAttemptCounter は AttemptCounter を返します。
func NewAttemptCounter(client *redis.Client, clock func() time.Time) repository.AttemptCounter {
	return &attemptCounter{client: client, clock: clock}
}

// Increment は、今の時間枠の試行回数を1増やします。
//
// 概要:
// 加算と有効期限の設定は、片方だけが反映されないようにまとめて実行します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - int: 増やした後の回数
//   - error: 失敗の内容
func (c *attemptCounter) Increment(ctx context.Context, userID uint) (int, error) {
	seconds := int64(window / time.Second)
	slot := c.clock().Unix() / seconds
	key := fmt.Sprintf("student:account_link_attempts:%d:%d", userID, slot)
	expireAt := time.Unix((slot+1)*seconds, 0).Add(expireMargin)

	var count *redis.IntCmd
	_, err := c.client.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		count = pipe.Incr(ctx, key)
		pipe.ExpireAt(ctx, key, expireAt)

		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("アカウント連携の試行回数の加算に失敗しました: %w", err)
	}

	return int(count.Val()), nil
}
