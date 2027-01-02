package rediscounter_test

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/yuta20253/edu-platform/go/internal/accountlinking/infrastructure/rediscounter"
	"github.com/yuta20253/edu-platform/go/internal/shared/redisclient"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func openRedis(t *testing.T) *redis.Client {
	t.Helper()

	client, err := redisclient.Open(os.Getenv("TEST_REDIS_URL"))
	if err != nil {
		t.Fatalf("Open() error = %v（TEST_REDIS_URLを設定してください）", err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})
	// Redisを書き換えるため、開発用の番号(0)には接続しない
	if client.Options().DB == 0 {
		t.Fatalf("TEST_REDIS_URLの接続先のDB番号が0です。テスト用の番号を指定してください")
	}

	return client
}

// newUserID は、他のテストとキーが重ならない利用者の識別子を返します。
// そのキーはテストの終了時に削除します。
func newUserID(t *testing.T, client *redis.Client) uint {
	t.Helper()

	n, err := strconv.ParseUint(testdb.Unique(t), 16, 32)
	if err != nil {
		t.Fatalf("ParseUint() error = %v", err)
	}
	t.Cleanup(func() {
		// t.Context() は後片付けの時点で取り消されている
		ctx := context.Background()
		keys, err := client.Keys(ctx, prefix(uint(n))+"*").Result()
		if err == nil && len(keys) > 0 {
			err = client.Del(ctx, keys...).Err()
		}
		if err != nil {
			t.Logf("キーを削除できませんでした: %v", err)
		}
	})

	return uint(n)
}

func prefix(userID uint) string {
	return "student:account_link_attempts:" + strconv.FormatUint(uint64(userID), 10) + ":"
}

// 期限切れで消えないよう、固定の時刻は将来にする。10分の枠の先頭の時刻
var windowStart = time.Date(2099, 3, 1, 3, 0, 0, 0, time.UTC)

// increment は、at を現在時刻として試行を1回数えます。
func increment(t *testing.T, client *redis.Client, userID uint, at time.Time) int {
	t.Helper()

	counter := rediscounter.NewAttemptCounter(client, func() time.Time { return at })
	got, err := counter.Increment(t.Context(), userID)
	if err != nil {
		t.Fatalf("Increment() error = %v", err)
	}

	return got
}

func TestAttemptCounter_Increment(t *testing.T) {
	client := openRedis(t)
	t.Run("同じ枠では回数が増え次の枠では1に戻る", func(t *testing.T) {
		userID := newUserID(t, client)
		steps := []struct {
			offset time.Duration
			want   int
		}{
			{offset: 0, want: 1},
			{offset: time.Minute, want: 2},
			{offset: 10*time.Minute - time.Second, want: 3},
			{offset: 10 * time.Minute, want: 1},
		}

		for _, step := range steps {
			if got := increment(t, client, userID, windowStart.Add(step.offset)); got != step.want {
				t.Errorf("%v後の Increment() = %d, want %d", step.offset, got, step.want)
			}
		}
	})

	t.Run("利用者ごとに数える", func(t *testing.T) {
		first, second := newUserID(t, client), newUserID(t, client)
		increment(t, client, first, windowStart)

		if got := increment(t, client, second, windowStart); got != 1 {
			t.Errorf("Increment() = %d, want 1", got)
		}
	})
}

func TestAttemptCounter_Increment_有効期限と失敗(t *testing.T) {
	client := openRedis(t)

	t.Run("有効期限は枠の終わりの後", func(t *testing.T) {
		userID := newUserID(t, client)
		increment(t, client, userID, windowStart.Add(9*time.Minute))

		key := prefix(userID) + strconv.FormatInt(windowStart.Unix()/600, 10)
		got, err := client.ExpireTime(t.Context(), key).Result()
		if err != nil {
			t.Fatalf("ExpireTime() error = %v", err)
		}

		expireAt := time.Unix(int64(got/time.Second), 0)
		end := windowStart.Add(10 * time.Minute)
		if expireAt.Before(end) || expireAt.After(end.Add(time.Minute)) {
			t.Errorf("有効期限 = %v, want %v から1分以内", expireAt.UTC(), end)
		}
	})

	t.Run("Redisに失敗したらエラー", func(t *testing.T) {
		// 何も待ち受けていないポートへ接続させる
		unreachable, err := redisclient.Open("redis://127.0.0.1:1/0")
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		t.Cleanup(func() {
			if err := unreachable.Close(); err != nil {
				t.Errorf("Close() error = %v", err)
			}
		})

		counter := rediscounter.NewAttemptCounter(unreachable, time.Now)

		if _, err := counter.Increment(t.Context(), 1); err == nil {
			t.Error("error = nil, want error")
		}
	})
}
