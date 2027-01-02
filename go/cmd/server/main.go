// Command server はAPIサーバーを起動します。
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yuta20253/edu-platform/go/internal/shared/config"
	"github.com/yuta20253/edu-platform/go/internal/shared/jobqueue"
	"github.com/yuta20253/edu-platform/go/internal/shared/jobqueue/worker"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/redisclient"
	"github.com/yuta20253/edu-platform/go/internal/user"
)

const (
	productionEnv = "production"
	// workerInterval はジョブのワーカーのポーリング間隔です。
	workerInterval = 5 * time.Second
)

// errNotImplemented は相手Contextが未実装の依存を呼んだときのエラーです。
var errNotImplemented = errors.New("相手Contextが未実装のため利用できません")

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to load config:", err)
		os.Exit(1)
	}

	logger, err := newLogger(cfg, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to create logger:", err)
		os.Exit(1)
	}

	db, err := connectDB(buildDSN(cfg))
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}

	a, err := setup(cfg, logger, db)
	if err != nil {
		logger.Error("failed to set up server", "error", err)
		os.Exit(1)
	}

	// ワーカーは SIGINT・SIGTERM で取り消される ctx で動かし、停止できるようにする
	workerCtx, stop := signalContext(context.Background())
	defer stop()

	// シグナルの登録中は、SIGINT・SIGTERM でプロセスが終了しない。router.Run は戻らないため、
	// defer の stop では登録が外れない。ワーカーを止めた時点で stop を呼んで既定の扱いに戻し、
	// 2回目のシグナルでプロセスが終了できるようにする
	stopOnDone(workerCtx, stop)

	jobWorker := worker.NewWorker(db, logger, newJobHandlers(a.userCtx))
	go jobWorker.Run(workerCtx, workerInterval)

	router := newRouter(logger, a)

	if err := router.Run(":" + cfg.Port); err != nil {
		logger.Error("failed to run server", "error", err)
		os.Exit(1)
	}
}

// setup は、認証用の鍵を検証し、Redis のクライアントを生成してから、各 Context を組み立てます。
//
// 概要:
// エラーの場合は起動しません。
//
// 引数:
//   - cfg: アプリの設定
//   - logger: ログの出力先
//   - db: DB接続
//
// 戻り値:
//   - *app: 組み立てたアプリ
//   - error: 失敗の内容
func setup(cfg *config.Config, logger *slog.Logger, db *gorm.DB) (*app, error) {
	if err := cfg.ValidateAuthKeys(); err != nil {
		return nil, err
	}

	redisClient, err := redisclient.Open(cfg.RedisURL)
	if err != nil {
		return nil, err
	}

	return assemble(cfg, logger, db, redisClient)
}

// newLogger は APP_ENV が production なら JSON 形式、それ以外は Text 形式のロガーを返します。
// LOG_LEVEL が空の場合は Info とします。
func newLogger(cfg *config.Config, w io.Writer) (*slog.Logger, error) {
	level := slog.LevelInfo
	if cfg.LogLevel != "" {
		if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
			return nil, fmt.Errorf("LOG_LEVELの解釈に失敗しました: %w", err)
		}
	}

	opts := &slog.HandlerOptions{Level: level}

	if cfg.AppEnv == productionEnv {
		return slog.New(slog.NewJSONHandler(w, opts)), nil
	}

	return slog.New(slog.NewTextHandler(w, opts)), nil
}

// buildDSN は、Gorm規約に従い、parseTime=true と loc=UTC を指定したDSNを組み立てます。
//
// 引数:
//   - cfg: アプリの設定
//
// 戻り値:
//   - string: DSN
func buildDSN(cfg *config.Config) string {
	c := mysql.NewConfig()
	c.User = cfg.DBUser
	c.Passwd = cfg.DBPassword
	c.Net = "tcp"
	c.Addr = fmt.Sprintf("%s:%d", cfg.DBHost, cfg.DBPort)
	c.DBName = cfg.DBName
	c.ParseTime = true
	c.Loc = time.UTC
	// Locは既定値(UTC)のときFormatDSNが出力しないため、Gorm規約のとおりloc=UTCをParamsで明示する
	c.Params = map[string]string{"charset": "utf8mb4", "loc": "UTC"}

	return c.FormatDSN()
}

// gormLogger は、GORMのログの出力先と設定を決めます。
//
// 概要:
// 出力先・ログレベル（Warn）・スロークエリの閾値（200ms）は既定のロガーと同じです。
// ただし、SQLのパラメータの値（メールアドレス・パスワードのハッシュなど）をログに出さないよう、値の代わりに ? を出します。
// レコードが見つからないだけのエラーも出力しません。
// 本番のログ基盤で扱いやすいよう、色の制御文字（ANSIエスケープ）は付けません。
// 一意制約違反のエラー文には重複した値（メールアドレスなど）が含まれるため、一意制約違反のログは出力しません。
//
// 引数:
//   - w: ログの出力先
//
// 戻り値:
//   - logger.Interface: GORMのロガー
func gormLogger(w io.Writer) logger.Interface {
	return uniqueViolationSilencer{Interface: logger.New(log.New(w, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Warn,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
			Colorful:                  false,
		})}
}

// mysqlDuplicateEntry は MySQL の一意制約違反のエラー番号です。
const mysqlDuplicateEntry = 1062

// uniqueViolationSilencer は、一意制約違反のときだけ Trace を出力しない logger です。
// 想定内のエラーとして呼び出し側が扱うため、ログに出す必要がありません。
type uniqueViolationSilencer struct {
	logger.Interface
}

// LogMode は、内側の logger のログレベルを変え、結果もこの型で包んで返します。
//
// 引数:
//   - level: ログレベル
//
// 戻り値:
//   - logger.Interface: ログレベルを変えたロガー
func (l uniqueViolationSilencer) LogMode(level logger.LogLevel) logger.Interface {
	return uniqueViolationSilencer{Interface: l.Interface.LogMode(level)}
}

// ParamsFilter は、内側の logger の ParamsFilter に委ねます。
//
// 概要:
// GORM は logger がこのメソッドを持つかどうかで SQL の値を伏せるため、包んだ型にも持たせる必要があります。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - sql: SQL
//   - params: SQL の値
//
// 戻り値:
//   - string: ログに出す SQL
//   - []any: ログに出す SQL の値
func (l uniqueViolationSilencer) ParamsFilter(
	ctx context.Context, sql string, params ...any,
) (string, []any) {
	if filter, ok := l.Interface.(gorm.ParamsFilter); ok {
		return filter.ParamsFilter(ctx, sql, params...)
	}

	return sql, params
}

// Trace は、一意制約違反のときは何も出力せず、それ以外は内側の logger に委ねます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - begin: SQL の開始時刻
//   - fc: SQL と影響した行数を返す関数
//   - err: SQL の実行で返ったエラー
func (l uniqueViolationSilencer) Trace(
	ctx context.Context, begin time.Time, fc func() (string, int64), err error,
) {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry {
		return
	}

	l.Interface.Trace(ctx, begin, fc, err)
}

// connectDB は、MySQLへ接続し、Pingで疎通を確認します。
//
// 引数:
//   - dsn: DSN
//
// 戻り値:
//   - *gorm.DB: DB接続
//   - error: 失敗の内容
func connectDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(gormmysql.Open(dsn), &gorm.Config{Logger: gormLogger(os.Stdout)})
	if err != nil {
		return nil, fmt.Errorf("データベースへの接続に失敗しました: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("データベース接続の取得に失敗しました: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("データベースへのPingに失敗しました: %w", err)
	}

	return db, nil
}

// newRouter は共通ミドルウェアを登録し、/api/v1 に各Contextのルートを登録したルーターを返します。
// ErrorHandler は AccessLogger の次に、Recovery は ErrorHandler の次に登録します。
// CORSミドルウェアは登録しません。
func newRouter(logger *slog.Logger, a *app) *gin.Engine {
	router := gin.New()
	router.Use(
		middleware.AccessLogger(logger),
		middleware.ErrorHandler(logger),
		middleware.Recovery(),
	)

	api := router.Group("/api/v1")
	auth := middleware.AuthMiddleware(a.authCtx.VerifyAccessToken)

	a.masterDataCtx.RegisterRoutes(api, auth)
	a.profileCtx.RegisterRoutes(api, auth)
	a.teacherPermissionCtx.RegisterRoutes(api, auth, middleware.RequireRole(a.enforcer))
	a.authCtx.RegisterRoutes(api, auth)
	a.curriculumCtx.RegisterRoutes(api, auth, middleware.RequireRole(a.enforcer))
	a.goalManagementCtx.RegisterRoutes(api, auth, middleware.RequireRole(a.enforcer))
	a.taskManagementCtx.RegisterRoutes(api, auth, middleware.RequireRole(a.enforcer))
	a.draftTaskCtx.RegisterRoutes(api, auth, middleware.RequireRole(a.enforcer))
	a.questionAnsweringCtx.RegisterRoutes(api, auth, middleware.RequireRole(a.enforcer))
	a.studyLogCtx.RegisterRoutes(api, auth, middleware.RequireRole(a.enforcer))
	a.dashboardCtx.RegisterRoutes(api, auth, middleware.RequireRole(a.enforcer))

	return router
}

// signalContext は、SIGINT・SIGTERM を受けると取り消される ctx を返します。
//
// 概要:
// 返した関数を呼ぶと、シグナルの受け取りをやめます。
//
// 引数:
//   - parent: 親のコンテキスト
//
// 戻り値:
//   - context.Context: シグナルで取り消される ctx
//   - context.CancelFunc: シグナルの受け取りをやめる関数
func signalContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
}

// stopOnDone は、ctx が取り消されたら stop を呼ぶ goroutine を起動します。
//
// 引数:
//   - ctx: 取り消しを待つコンテキスト
//   - stop: 取り消し後に呼ぶ関数
//
// 戻り値:
//   - <-chan struct{}: stop を呼び終えた時点で閉じられるチャネル
func stopOnDone(ctx context.Context, stop func()) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)

		<-ctx.Done()
		stop()
	}()

	return done
}

// newJobHandlers は各Contextのジョブのハンドラを、ジョブ種別ごとにまとめます。
func newJobHandlers(userCtx *user.Context) jobqueue.HandlerMap {
	return jobqueue.HandlerMap{
		user.InvitationEmailJobType: userCtx.InvitationEmailHandler(),
	}
}

// unimplementedSchoolCodeReader は master-data が未実装の間に user へ渡す SchoolCodeReader です。
type unimplementedSchoolCodeReader struct{}

var _ user.SchoolCodeReader = unimplementedSchoolCodeReader{}

// FindSchoolCode は、常に errNotImplemented を返します。
//
// 戻り値:
//   - string: 常に空文字
//   - error: 失敗の内容
//
// エラー:
//   - errNotImplemented: 常に返す
func (unimplementedSchoolCodeReader) FindSchoolCode(context.Context, uint) (string, error) {
	return "", fmt.Errorf("学校コードの取得: %w", errNotImplemented)
}
