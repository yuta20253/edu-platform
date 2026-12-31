// Package jobqueue は非同期ジョブの登録と処理のためのインターフェースを提供します。
// jobs テーブルを扱う実装とワーカーは GORM に依存するため worker パッケージに置きます。
package jobqueue

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// JobPublisher はジョブを登録します。
// runAfter に現在時刻を渡すと即時実行相当、未来の時刻を渡すとスケジュール実行になります。
type JobPublisher interface {
	// Publish は、ジョブを登録します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - jobType: ジョブの種別
	//   - payload: ジョブに渡すデータ
	//   - runAfter: この時刻以降に実行する
	//
	// 戻り値:
	//   - error: 失敗の内容
	Publish(ctx context.Context, jobType string, payload any, runAfter time.Time) error
}

// Handler はジョブ1件を処理します。payload は登録時の payload を JSON にしたものです。
// 同じジョブが再試行されても結果が変わらないよう、冪等に実装します。
type Handler func(ctx context.Context, payload []byte) error

// HandlerMap はジョブの種別(type)ごとのハンドラです。
type HandlerMap map[string]Handler

// ErrPermanent は、再試行しても結果が変わらない失敗を表します。
var ErrPermanent = errors.New("permanent job failure")

// Permanent は、err を、再試行しない失敗として包みます。
//
// 概要:
// ワーカーは errors.Is(err, ErrPermanent) で判別し、再試行せずに failed にします。
//
// 引数:
//   - err: 元のエラー
//
// 戻り値:
//   - error: 失敗の内容
func Permanent(err error) error {
	return fmt.Errorf("%w: %w", ErrPermanent, err)
}
