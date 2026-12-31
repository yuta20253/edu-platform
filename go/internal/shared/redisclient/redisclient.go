// Package redisclient は、Redis のクライアントを生成します。
package redisclient

import (
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// timeout は、接続・読み取り・書き込みのそれぞれの待ち時間の上限です。
// Redis の障害時にリクエストが長く止まらないように短くします。
const timeout = 300 * time.Millisecond

// Open は、接続先の URL を解釈してクライアントを返します。
//
// 概要:
// 接続は最初の操作で行います。
//
// 引数:
//   - url: 接続先の URL
//
// 戻り値:
//   - *redis.Client: Redisのクライアント
//   - error: 失敗の内容
//
// エラー:
//   - 接続先を解釈できないエラー: url の形が正しくない
func Open(url string) (*redis.Client, error) {
	options, err := redis.ParseURL(url)
	if err != nil {
		// URL にはパスワードが含まれることがあるため、元のエラーは含めない
		return nil, fmt.Errorf("Redisの接続先（REDIS_URL）の解釈に失敗しました")
	}

	// 加算などのコマンドが二重に実行されないように、自動の再試行はしない
	options.MaxRetries = -1
	options.DialTimeout = timeout
	options.ReadTimeout = timeout
	options.WriteTimeout = timeout
	// 接続を試みる回数。指定しないと複数回になり、そのぶん待ちが延びる
	options.DialerRetries = 1

	return redis.NewClient(options), nil
}
