package redisclient_test

import (
	"bufio"
	"net"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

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
			_, err := redisclient.Open(url)
			if err == nil || !strings.Contains(err.Error(), "REDIS_URL") {
				t.Errorf("Open(%q) error = %v, want REDIS_URLを含むエラー", url, err)
			}
		})
	}
}

// dropOnIncr は、INCR を受け取ると応答せずに接続を切る偽の Redis です。
// 接続先の URL と、届いた INCR の回数を返します。
func dropOnIncr(t *testing.T) (string, *atomic.Int32) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Listen() error = %v", err)
	}
	t.Cleanup(func() { _ = listener.Close() })

	received := new(atomic.Int32)
	serve := func(conn net.Conn) {
		defer func() { _ = conn.Close() }()

		reader := bufio.NewReader(conn)
		for {
			name, err := readCommand(reader)
			if err != nil {
				return
			}
			reply := "+OK\r\n"
			switch name {
			case "incr":
				received.Add(1)

				return
			case "hello":
				reply = "-ERR unknown command\r\n"
			}
			if _, err := conn.Write([]byte(reply)); err != nil {
				return
			}
		}
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go serve(conn)
		}
	}()

	return "redis://" + listener.Addr().String() + "/0", received
}

// readCommand は、RESP の配列で送られたコマンドを1つ読み、コマンド名を返します。
func readCommand(reader *bufio.Reader) (string, error) {
	readLine := func() (string, error) {
		line, err := reader.ReadString('\n')

		return strings.TrimSpace(line), err
	}

	header, err := readLine()
	if err != nil {
		return "", err
	}
	count, err := strconv.Atoi(strings.TrimPrefix(header, "*"))
	if err != nil {
		return "", err
	}
	var name string
	for i := range count {
		// 引数の長さの行と、値の行
		if _, err := readLine(); err != nil {
			return "", err
		}
		value, err := readLine()
		if err != nil {
			return "", err
		}
		if i == 0 {
			name = strings.ToLower(value)
		}
	}

	return name, nil
}

func TestOpen_再試行しない(t *testing.T) {
	url, received := dropOnIncr(t)
	client, err := redisclient.Open(url)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})

	if err := client.Incr(t.Context(), "key").Err(); err == nil {
		t.Error("Incr() error = nil, want error")
	}
	if got := received.Load(); got != 1 {
		t.Errorf("届いた INCR = %d回, want 1回", got)
	}
}

func TestOpen_待ち時間の上限(t *testing.T) {
	t.Run("URLの指定にかかわらず0.3秒で、接続は1回だけ試みる", func(t *testing.T) {
		client, err := redisclient.Open(
			"redis://example.invalid:6379/0?dial_timeout=10s&read_timeout=10s&write_timeout=10s")
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		t.Cleanup(func() {
			if err := client.Close(); err != nil {
				t.Errorf("Close() error = %v", err)
			}
		})

		got := client.Options()
		want := 300 * time.Millisecond
		if got.DialTimeout != want || got.ReadTimeout != want || got.WriteTimeout != want {
			t.Errorf("タイムアウト = %v, %v, %v, want %v",
				got.DialTimeout, got.ReadTimeout, got.WriteTimeout, want)
		}
		if got.DialerRetries != 1 {
			t.Errorf("DialerRetries = %d, want 1", got.DialerRetries)
		}
	})

	t.Run("応答が無ければ打ち切る", func(t *testing.T) {
		// 接続は受け付けるが、何も返さない
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("Listen() error = %v", err)
		}
		t.Cleanup(func() { _ = listener.Close() })
		client, err := redisclient.Open("redis://" + listener.Addr().String() + "/0")
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		t.Cleanup(func() {
			if err := client.Close(); err != nil {
				t.Errorf("Close() error = %v", err)
			}
		})

		started := time.Now()
		if err := client.Ping(t.Context()).Err(); err == nil {
			t.Error("Ping() error = nil, want error")
		}
		if elapsed := time.Since(started); elapsed > time.Second {
			t.Errorf("所要時間 = %v, want 1秒以内", elapsed)
		}
	})
}
