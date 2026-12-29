package redisclient_test

import (
	"os"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/redisclient"
)

func TestOpen(t *testing.T) {
	t.Run("URLを解釈して接続できるクライアントを返す", func(t *testing.T) {
		client, err := redisclient.Open(os.Getenv("TEST_REDIS_URL"))
		if err != nil {
			t.Fatalf("Open() error = %v（TEST_REDIS_URLを設定してください）", err)
		}
		t.Cleanup(func() {
			if err := client.Close(); err != nil {
				t.Errorf("Close() error = %v", err)
			}
		})
		if client.Options().DB == 0 {
			t.Fatalf("TEST_REDIS_URLの接続先のDB番号が0です。テスト用の番号を指定してください")
		}

		if err := client.Ping(t.Context()).Err(); err != nil {
			t.Errorf("Ping() error = %v", err)
		}
	})

	t.Run("接続先の番号とパスワードを反映する", func(t *testing.T) {
		client, err := redisclient.Open("redis://:secret@example.invalid:6380/3")
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		t.Cleanup(func() {
			if err := client.Close(); err != nil {
				t.Errorf("Close() error = %v", err)
			}
		})

		got := client.Options()
		if got.Addr != "example.invalid:6380" || got.DB != 3 || got.Password != "secret" {
			t.Errorf("Options() = %s, %d", got.Addr, got.DB)
		}
	})

	for name, url := range map[string]string{
		"空": "", "Redisでないスキーム": "http://localhost:6379",
	} {
		t.Run(name+"はエラー", func(t *testing.T) {
			if _, err := redisclient.Open(url); err == nil {
				t.Errorf("Open(%q) error = nil, want error", url)
			}
		})
	}
}
