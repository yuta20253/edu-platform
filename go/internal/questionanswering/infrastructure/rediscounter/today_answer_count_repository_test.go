package rediscounter_test

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/rediscounter"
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
	return "student:today_answer_count:" + strconv.FormatUint(uint64(userID), 10) + ":"
}

// clockAt は、固定の時刻を返す現在時刻の取得手段です。
func clockAt(at time.Time) func() time.Time {
	return func() time.Time { return at }
}

// 期限切れで消えないよう、固定の時刻は将来にする
var noon = time.Date(2099, 3, 1, 3, 0, 0, 0, time.UTC)

func TestTodayAnswerCountRepository_Increment(t *testing.T) {
	client := openRedis(t)
	userID := newUserID(t, client)
	repo := rediscounter.NewTodayAnswerCountRepository(client, clockAt(noon))

	for want := 1; want <= 3; want++ {
		if err := repo.Increment(t.Context(), userID); err != nil {
			t.Fatalf("Increment() error = %v", err)
		}
		got, err := repo.Find(t.Context(), userID)
		if err != nil || got != want {
			t.Errorf("Find() = %d, %v, want %d", got, err, want)
		}
	}

	value, err := client.Get(t.Context(), prefix(userID)+"2099-03-01").Result()
	if err != nil || value != "3" {
		t.Errorf("キーの値 = %q, %v, want 3", value, err)
	}
}

func TestTodayAnswerCountRepository_有効期限(t *testing.T) {
	client := openRedis(t)
	userID := newUserID(t, client)
	repo := rediscounter.NewTodayAnswerCountRepository(client, clockAt(noon))
	key := prefix(userID) + "2099-03-01"
	expireTime := func() int64 {
		t.Helper()

		got, err := client.ExpireTime(t.Context(), key).Result()
		if err != nil {
			t.Fatalf("ExpireTime() error = %v", err)
		}

		return int64(got / time.Second)
	}

	if err := repo.Increment(t.Context(), userID); err != nil {
		t.Fatalf("Increment() error = %v", err)
	}
	// 日本時間の 3/1 の終わり（23:59:59.999...）の5分後
	jst := time.FixedZone("Asia/Tokyo", 9*60*60)
	want := time.Date(2099, 3, 2, 0, 4, 59, 0, jst).Unix()
	if got := expireTime(); got != want {
		t.Errorf("有効期限 = %d, want %d", got, want)
	}

	changed := want + 3600
	if err := client.ExpireAt(t.Context(), key, time.Unix(changed, 0)).Err(); err != nil {
		t.Fatalf("ExpireAt() error = %v", err)
	}
	if err := repo.Increment(t.Context(), userID); err != nil {
		t.Fatalf("Increment() error = %v", err)
	}
	if got := expireTime(); got != changed {
		t.Errorf("2回目の加算で有効期限が変わりました: %d, want %d", got, changed)
	}
}

func TestTodayAnswerCountRepository_日付の境界(t *testing.T) {
	client := openRedis(t)
	userID := newUserID(t, client)
	now := time.Date(2099, 3, 1, 14, 59, 59, 0, time.UTC) // 日本時間の 3/1 23:59:59
	repo := rediscounter.NewTodayAnswerCountRepository(client,
		func() time.Time { return now })

	if err := repo.Increment(t.Context(), userID); err != nil {
		t.Fatalf("Increment() error = %v", err)
	}
	now = now.Add(time.Second) // 日本時間の 3/2 0:00:00
	if got, err := repo.Find(t.Context(), userID); err != nil || got != 0 {
		t.Errorf("日付が変わった後の Find() = %d, %v, want 0", got, err)
	}
	if err := repo.Increment(t.Context(), userID); err != nil {
		t.Fatalf("Increment() error = %v", err)
	}

	for _, date := range []string{"2099-03-01", "2099-03-02"} {
		value, err := client.Get(t.Context(), prefix(userID)+date).Result()
		if err != nil || value != "1" {
			t.Errorf("%sの値 = %q, %v, want 1", date, value, err)
		}
	}
}

func TestTodayAnswerCountRepository_Find_キーなし(t *testing.T) {
	client := openRedis(t)
	repo := rediscounter.NewTodayAnswerCountRepository(client, time.Now)

	got, err := repo.Find(t.Context(), newUserID(t, client))
	if err != nil || got != 0 {
		t.Errorf("Find() = %d, %v, want 0", got, err)
	}
}

func TestTodayAnswerCountRepository_障害(t *testing.T) {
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
	repo := rediscounter.NewTodayAnswerCountRepository(unreachable, time.Now)

	if _, err := repo.Find(t.Context(), 1); err == nil {
		t.Error("Find() error = nil, want error")
	}
	if err := repo.Increment(t.Context(), 1); err == nil {
		t.Error("Increment() error = nil, want error")
	}
}
