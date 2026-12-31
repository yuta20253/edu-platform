package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yuta20253/edu-platform/go/internal/shared/jobqueue"
)

const (
	defaultBatchSize         = 10
	defaultHeartbeatInterval = 30 * time.Second
	defaultReclaimAfter      = 3 * time.Minute
)

// Worker は jobs テーブルをポーリングし、登録済みのハンドラでジョブを処理します。
type Worker struct {
	db                *gorm.DB
	logger            *slog.Logger
	handlers          jobqueue.HandlerMap
	batchSize         int
	heartbeatInterval time.Duration
	reclaimAfter      time.Duration
}

// NewWorker は Worker を返します。
// 回収の閾値(reclaimAfter)はハートビート間隔の3倍にしています。
func NewWorker(db *gorm.DB, logger *slog.Logger, handlers jobqueue.HandlerMap) *Worker {
	return &Worker{
		db:                db,
		logger:            logger,
		handlers:          handlers,
		batchSize:         defaultBatchSize,
		heartbeatInterval: defaultHeartbeatInterval,
		reclaimAfter:      defaultReclaimAfter,
	}
}

// Run は、起動時と interval ごとに、ジョブの回収と処理を行います。
//
// 概要:
// 処理中のまま止まったジョブの回収と、実行可能なジョブの取得・処理を行います。
// ctx がキャンセルされると戻ります。
//
// 引数:
//   - ctx: キャンセルで停止するコンテキスト
//   - interval: 実行の間隔
func (w *Worker) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		w.runOnce(ctx)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *Worker) runOnce(ctx context.Context) {
	if err := w.reclaim(ctx); err != nil {
		w.logger.ErrorContext(ctx, "failed to reclaim jobs", "error", err)
	}

	jobs, err := w.fetch(ctx, w.batchSize)
	if err != nil {
		w.logger.ErrorContext(ctx, "failed to fetch jobs", "error", err)
		return
	}

	for _, job := range jobs {
		w.process(ctx, job)
	}
}

// fetch は、実行可能なジョブを排他的に取得し、processing へ遷移させます。
//
// 概要:
// 取得と遷移は同一トランザクションで行います。
// 取得時に attempts を加算するため、返す Job の Attempts は加算後の値です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - limit: 取得する件数の上限
//
// 戻り値:
//   - []Job: 取得したジョブ
//   - error: 失敗の内容
func (w *Worker) fetch(ctx context.Context, limit int) ([]Job, error) {
	var jobs []Job

	err := retryOnDeadlock(func() error {
		return w.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var err error
			jobs, err = lockAndStartJobs(tx, limit)

			return err
		})
	})
	if err != nil {
		return nil, fmt.Errorf("ジョブの取得に失敗しました: %w", err)
	}

	for i := range jobs {
		jobs[i].Status = StatusProcessing
		jobs[i].Attempts++
	}

	return jobs, nil
}

// lockAndStartJobs は、実行可能なジョブを排他的に取得し、processing へ遷移させます。
//
// 概要:
// SKIP LOCKED で取得し、同じトランザクションで遷移させます（attempts を加算します）。
//
// 引数:
//   - tx: トランザクション
//   - limit: 取得する件数の上限
//
// 戻り値:
//   - []Job: 取得したジョブ。無ければ nil
//   - error: 失敗の内容
func lockAndStartJobs(tx *gorm.DB, limit int) ([]Job, error) {
	var jobs []Job

	if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where("status = ? AND run_after <= ?", StatusPending, time.Now()).
		Order("run_after").
		Limit(limit).
		Find(&jobs).Error; err != nil {
		return nil, err
	}

	if len(jobs) == 0 {
		return nil, nil
	}

	ids := make([]uint, 0, len(jobs))
	for _, j := range jobs {
		ids = append(ids, j.ID)
	}

	if err := tx.Model(&Job{}).Where("id IN ?", ids).
		Updates(map[string]any{
			"status":   StatusProcessing,
			"attempts": gorm.Expr("attempts + 1"),
		}).Error; err != nil {
		return nil, err
	}

	return jobs, nil
}

// fetchDeadlockAttempts は、ジョブの取得がデッドロックで失敗したときに、取得を試みる回数の上限です。
// 複数のワーカーが同時に取得すると、REPEATABLE READ の SELECT ... FOR UPDATE SKIP LOCKED が
// (status, run_after) のインデックスの末尾を含む next-key ロックを互いに持ち、続く UPDATE
// （status の変更によるインデックスへの差し込み）が互いの挿入待ちになってデッドロックになることがある。
// MySQL はデッドロックで取り消されたトランザクションを再実行することを推奨しているため、少数回やり直す。
const fetchDeadlockAttempts = 3

// mysqlDeadlock はMySQLのデッドロックのエラー番号です。
const mysqlDeadlock = 1213

// isDeadlock は、err がMySQLのデッドロック（エラー番号1213）かどうかを返します。
//
// 引数:
//   - err: 調べるエラー
//
// 戻り値:
//   - bool: デッドロックなら真
func isDeadlock(err error) bool {
	var myErr *mysql.MySQLError

	return errors.As(err, &myErr) && myErr.Number == mysqlDeadlock
}

// retryOnDeadlock は、fn を実行し、デッドロックで失敗した場合に限りやり直します。
//
// 概要:
// fetchDeadlockAttempts 回まで実行します。デッドロック以外のエラーはすぐに返し、
// やり直しても失敗した場合は最後のエラーを返します。
//
// 引数:
//   - fn: 実行する処理
//
// 戻り値:
//   - error: 失敗の内容
func retryOnDeadlock(fn func() error) error {
	var err error

	for range fetchDeadlockAttempts {
		err = fn()
		if !isDeadlock(err) {
			return err
		}
	}

	return err
}

// reclaim は、processing のまま更新されていないジョブを回収します。
//
// 概要:
// updated_at が reclaimAfter を超えて更新されていないジョブが対象です。
// 試行回数が上限に達していれば failed、そうでなければ pending に戻します。
//
// 引数:
//   - ctx: ワーカーのコンテキスト
//
// 戻り値:
//   - error: 失敗の内容
func (w *Worker) reclaim(ctx context.Context) error {
	threshold := time.Now().Add(-w.reclaimAfter)

	stale := func() *gorm.DB {
		return w.db.WithContext(ctx).Model(&Job{}).
			Where("status = ? AND updated_at < ?", StatusProcessing, threshold)
	}

	if err := stale().Where("attempts >= max_attempts").
		Update("status", StatusFailed).Error; err != nil {
		return fmt.Errorf("ジョブのfailedへの回収に失敗しました: %w", err)
	}

	if err := stale().Where("attempts < max_attempts").
		Update("status", StatusPending).Error; err != nil {
		return fmt.Errorf("ジョブのpendingへの回収に失敗しました: %w", err)
	}

	return nil
}

// process は、ハンドラを呼び出し、結果に応じてジョブの状態を更新します。
//
// 概要:
// 失敗はここで1回だけログに出力します。
//
// 引数:
//   - ctx: ワーカーのコンテキスト
//   - job: 処理するジョブ
func (w *Worker) process(ctx context.Context, job Job) {
	err := w.runHandler(ctx, job)

	// ctxがキャンセルされた場合でも、処理結果は記録する
	if recordErr := w.record(context.WithoutCancel(ctx), job, err); recordErr != nil {
		w.logger.ErrorContext(ctx, "failed to record job result",
			"job_id", job.ID, "job_type", job.Type, "error", recordErr)
	}

	if err != nil {
		w.logger.LogAttrs(ctx, failureLevel(job, err), "job failed",
			slog.Uint64("job_id", uint64(job.ID)),
			slog.String("job_type", job.Type),
			slog.Int("attempts", job.Attempts),
			slog.Any("error", err),
		)
	}
}

// failureLevel は、失敗のログレベルを返します。
//
// 概要:
// これ以上再試行しない失敗（上限到達・Permanent）は Error です。
//
// 引数:
//   - job: 失敗したジョブ
//   - err: 失敗の内容
//
// 戻り値:
//   - slog.Level: ログレベル
func failureLevel(job Job, err error) slog.Level {
	if job.Attempts >= job.MaxAttempts || errors.Is(err, jobqueue.ErrPermanent) {
		return slog.LevelError
	}

	return slog.LevelWarn
}

// runHandler は、ハートビートで囲んでハンドラを実行します。
//
// 概要:
// ハンドラのpanicは recover し、このジョブの失敗として扱います。
//
// 引数:
//   - ctx: ワーカーのコンテキスト
//   - job: 実行するジョブ
//
// 戻り値:
//   - error: 失敗の内容
func (w *Worker) runHandler(ctx context.Context, job Job) (err error) {
	hbCtx, stop := context.WithCancel(ctx)
	hbDone := make(chan struct{})

	go func() {
		defer close(hbDone)
		w.heartbeat(hbCtx, job.ID)
	}()

	defer func() {
		stop()
		<-hbDone
	}()

	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("ジョブの処理中にpanicしました: %v", r)
		}
	}()

	handler, ok := w.handlers[job.Type]
	if !ok {
		return fmt.Errorf("ジョブの種別 %q のハンドラが登録されていません", job.Type)
	}

	return handler(ctx, []byte(job.Payload))
}

func (w *Worker) heartbeat(ctx context.Context, jobID uint) {
	ticker := time.NewTicker(w.heartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// 既に回収された行を生き返らせないよう、statusが processing の間だけ更新する
			err := w.db.WithContext(ctx).Model(&Job{}).
				Where("id = ? AND status = ?", jobID, StatusProcessing).
				Update("updated_at", time.Now()).Error
			if err != nil && ctx.Err() == nil {
				w.logger.WarnContext(ctx, "failed to update job heartbeat",
					"job_id", jobID, "error", err)
			}
		}
	}
}

func (w *Worker) record(ctx context.Context, job Job, handlerErr error) error {
	next := StatusCompleted

	switch {
	case handlerErr == nil:
	case job.Attempts >= job.MaxAttempts, errors.Is(handlerErr, jobqueue.ErrPermanent):
		// 試行回数が上限に達した、または再試行しても結果が変わらない（Permanent）
		next = StatusFailed
	default:
		next = StatusPending
	}

	if err := w.db.WithContext(ctx).Model(&Job{}).
		Where("id = ? AND status = ?", job.ID, StatusProcessing).
		Update("status", next).Error; err != nil {
		return fmt.Errorf("ジョブの状態の更新に失敗しました: %w", err)
	}

	return nil
}
