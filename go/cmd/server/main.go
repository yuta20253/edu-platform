// Command server はAPIサーバーを起動します。
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/shared/config"
	"github.com/yuta20253/edu-platform/go/internal/shared/jobqueue"
	"github.com/yuta20253/edu-platform/go/internal/shared/jobqueue/worker"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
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

	userCtx := newUserContext(db, logger, cfg)

	// ワーカーは SIGINT・SIGTERM で取り消される ctx で動かし、停止できるようにする
	workerCtx, stop := signalContext(context.Background())
	defer stop()

	// シグナルの登録中は、SIGINT・SIGTERM でプロセスが終了しない。router.Run は戻らないため、
	// defer の stop では登録が外れない。ワーカーを止めた時点で stop を呼んで既定の扱いに戻し、
	// 2回目のシグナルでプロセスが終了できるようにする
	stopOnDone(workerCtx, stop)

	jobWorker := worker.NewWorker(db, logger, newJobHandlers(userCtx))
	go jobWorker.Run(workerCtx, workerInterval)

	router := newRouter(logger, db)

	if err := router.Run(":" + cfg.Port); err != nil {
		logger.Error("failed to run server", "error", err)
		os.Exit(1)
	}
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

// buildDSN は Gorm規約に従い、parseTime=true と loc=UTC を指定したDSNを組み立てます。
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

// gormLogger はGORMのログの出力先 w と設定を決めます。出力先・ログレベル（Warn）・
// スロークエリの閾値（200ms）は既定のロガーと同じです。ただし、SQLのパラメータの値
// （メールアドレス・パスワードのハッシュなど）をログに出さないよう、値の代わりに ? を出します。
// レコードが見つからないだけのエラーも出力しません。
// 本番のログ基盤で扱いやすいよう、色の制御文字（ANSIエスケープ）は付けません。
// 一意制約違反のエラー文には重複した値（メールアドレスなど）が含まれるため、
// 一意制約違反のログは出力しません。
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

// LogMode は内側の logger のログレベルを変え、結果もこの型で包んで返します。
func (l uniqueViolationSilencer) LogMode(level logger.LogLevel) logger.Interface {
	return uniqueViolationSilencer{Interface: l.Interface.LogMode(level)}
}

// ParamsFilter は内側の logger の ParamsFilter に委ねます。GORM は logger がこのメソッドを
// 持つかどうかで SQL の値を伏せるため、包んだ型にも持たせる必要があります。
func (l uniqueViolationSilencer) ParamsFilter(
	ctx context.Context, sql string, params ...any,
) (string, []any) {
	if filter, ok := l.Interface.(gorm.ParamsFilter); ok {
		return filter.ParamsFilter(ctx, sql, params...)
	}

	return sql, params
}

// Trace は、一意制約違反のときは何も出力せず、それ以外は内側の logger に委ねます。
func (l uniqueViolationSilencer) Trace(
	ctx context.Context, begin time.Time, fc func() (string, int64), err error,
) {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) && mysqlErr.Number == mysqlDuplicateEntry {
		return
	}

	l.Interface.Trace(ctx, begin, fc, err)
}

// connectDB はMySQLへ接続し、Pingで疎通を確認します。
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
// ErrorHandler は AccessLogger の次に登録します。CORSミドルウェアは登録しません。
func newRouter(logger *slog.Logger, db *gorm.DB) *gin.Engine {
	router := gin.New()
	router.Use(
		middleware.AccessLogger(logger),
		middleware.ErrorHandler(logger),
	)

	api := router.Group("/api/v1")
	// 認証ミドルウェア（AuthMiddleware）が実装されたら、rejectAllRequests を実物に差し替える
	masterdata.NewContext(db, logger).RegisterRoutes(api, rejectAllRequests)

	return router
}

// rejectAllRequests は、常に401で中断する仮の認証ミドルウェアです。
// 認証ミドルウェアが実装されるまでの間、認証が必要なルートが認証なしで公開されないようにします。
// 認証ミドルウェアが実装されたら実物に差し替えます。公開前に差し替える必要があります。
func rejectAllRequests(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"errors": []string{"ログインしてください"}})
}

// signalContext は、SIGINT・SIGTERM を受けると取り消される ctx を返します。
// 返した関数を呼ぶと、シグナルの受け取りをやめます。
func signalContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
}

// stopOnDone は、ctx が取り消されたら stop を呼ぶ goroutine を起動します。
// 返すチャネルは、stop を呼び終えた時点で閉じられます。
func stopOnDone(ctx context.Context, stop func()) <-chan struct{} {
	done := make(chan struct{})

	go func() {
		defer close(done)

		<-ctx.Done()
		stop()
	}()

	return done
}

// newUserContext は user Context を組み立てます。TokenIssuer（authentication）・SchoolCodeReader
// （master-data）は相手Contextが未実装のため、「未実装」エラーを返す実装を渡します。
// 相手Contextの実装後に infrastructure/contextadapter/ の実装へ差し替えます。
func newUserContext(db *gorm.DB, logger *slog.Logger, cfg *config.Config) *user.Context {
	return user.NewContext(db, logger,
		unimplementedTokenIssuer{}, unimplementedSchoolCodeReader{}, cfg.FrontendURL)
}

// newJobHandlers は各Contextのジョブのハンドラを、ジョブ種別ごとにまとめます。
func newJobHandlers(userCtx *user.Context) jobqueue.HandlerMap {
	return jobqueue.HandlerMap{
		user.InvitationEmailJobType: userCtx.InvitationEmailHandler(),
	}
}

// unimplementedTokenIssuer は authentication が未実装の間に user へ渡す TokenIssuer です。
type unimplementedTokenIssuer struct{}

var _ user.TokenIssuer = unimplementedTokenIssuer{}

// IssueInvitationToken は常に errNotImplemented を返します。
func (unimplementedTokenIssuer) IssueInvitationToken(context.Context, uint) (string, error) {
	return "", fmt.Errorf("招待トークンの発行: %w", errNotImplemented)
}

// unimplementedSchoolCodeReader は master-data が未実装の間に user へ渡す SchoolCodeReader です。
type unimplementedSchoolCodeReader struct{}

var _ user.SchoolCodeReader = unimplementedSchoolCodeReader{}

// FindSchoolCode は常に errNotImplemented を返します。
func (unimplementedSchoolCodeReader) FindSchoolCode(context.Context, uint) (string, error) {
	return "", fmt.Errorf("学校コードの取得: %w", errNotImplemented)
}
