package contextadapter_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/yuta20253/edu-platform/go/internal/dashboard/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering"
	"github.com/yuta20253/edu-platform/go/internal/shared/redisclient"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// answeredAt は、当日の基準になる時刻です。日本時間では 2027-01-03 です。
var answeredAt = time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC)

func TestTodayAnswerCountDirectory(t *testing.T) {
	t.Run("件数を返す", assertReturnsCount)
	t.Run("失敗は吸収しない", assertReturnsError)
}

func openRedis(t *testing.T) *redis.Client {
	t.Helper()

	client, err := redisclient.Open(os.Getenv("TEST_REDIS_URL"))
	if err != nil {
		t.Fatalf("Open() error = %v（TEST_REDIS_URLを設定してください）", err)
	}
	// Redisを書き換えるため、開発用の番号(0)には接続しない
	if client.Options().DB == 0 {
		t.Fatalf("TEST_REDIS_URLの接続先のDB番号が0です。テスト用の番号を指定してください")
	}

	return client
}

func newAnswers(client *redis.Client) *questionanswering.Context {
	return questionanswering.NewContext(
		nil, slog.New(slog.DiscardHandler), client,
		func() time.Time { return answeredAt }, nil, nil, nil)
}

func assertReturnsCount(t *testing.T) {
	client := openRedis(t)
	n, err := strconv.ParseUint(testdb.Unique(t), 16, 32)
	if err != nil {
		t.Fatalf("ParseUint() error = %v", err)
	}
	userID := uint(n)
	key := fmt.Sprintf("student:today_answer_count:%d:2027-01-03", userID)
	t.Cleanup(func() {
		// t.Context() は後片付けの時点で取り消されている
		cleanupErr := errors.Join(
			client.Del(context.Background(), key).Err(), client.Close(),
		)
		if cleanupErr != nil {
			t.Errorf("後片付けに失敗しました: %v", cleanupErr)
		}
	})
	if setErr := client.Set(context.Background(), key, 4, time.Minute).Err(); setErr != nil {
		t.Fatalf("Set() error = %v", setErr)
	}
	directory := contextadapter.NewTodayAnswerCountDirectory(newAnswers(client))

	got, err := directory.FindTodayAnswerCount(context.Background(), userID)

	if err != nil || got != 4 {
		t.Errorf("FindTodayAnswerCount() = %d, %v, want 4", got, err)
	}
}

func assertReturnsError(t *testing.T) {
	client := openRedis(t)
	if err := client.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	directory := contextadapter.NewTodayAnswerCountDirectory(newAnswers(client))

	_, err := directory.FindTodayAnswerCount(context.Background(), 1)

	if !errors.Is(err, redis.ErrClosed) || err == redis.ErrClosed {
		t.Errorf("error = %v, want redis.ErrClosed をラップしたエラー", err)
	}
}
