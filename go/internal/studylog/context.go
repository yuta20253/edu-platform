// Package studylog は、生徒の学習ログを扱う study-log Context です。
// 生徒向けの学習の開始と完了の操作と、他Contextへ公開する集計の操作を提供します。
package studylog

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
	"github.com/yuta20253/edu-platform/go/internal/studylog/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/studylog/presentation"
	"github.com/yuta20253/edu-platform/go/internal/studylog/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// Context は、study-log Context の依存関係と公開操作を持ちます。
type Context struct {
	svc             *application.Service
	studyLogHandler *handler.StudyLogHandler
}

// NewContext は、study-log Context を組み立てます。
func NewContext(db *gorm.DB, tasks *taskmanagement.Context) *Context {
	return &Context{
		svc: application.NewService(application.NewStudyLogStatsStore(db)),
		studyLogHandler: handler.NewStudyLogHandler(
			db, application.NewStudyLogStore(db),
			contextadapter.NewTaskUnitDirectory(tasks), contextadapter.NewTaskStarter(tasks),
		),
	}
}

// RegisterRoutes は、study-log のエンドポイントを登録します。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証Middleware
//   - requireStudent: student ロールの確認Middleware
func (c *Context) RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
) {
	presentation.RegisterRoutes(rg, auth, requireStudent, c.studyLogHandler)
}

// FindStudiedDates は、利用者が学習した日本時間の暦日を返します。
//
// 概要:
// 認可は呼び出し側が行います。暦日は時刻が0時の time.UTC の値で、並び順は決めていません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - []time.Time: 暦日の一覧
//   - error: 失敗の内容
func (c *Context) FindStudiedDates(ctx context.Context, userID uint) ([]time.Time, error) {
	return c.svc.FindStudiedDates(ctx, userID)
}

// SumStudyMinutesByDate は、利用者の学習時間を日本時間の暦日ごとに合計して返します。
//
// 概要:
// 認可は呼び出し側が行います。期間は両端を含みます。学習ログのない日は含めません。
// from・to は日付の部分を日本時間の暦日として扱い、時刻は見ません。
// 現在の日を渡すときは、日本時間にしてから渡します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - []DailyStudyMinutes: 暦日ごとの合計
//   - error: 失敗の内容
func (c *Context) SumStudyMinutesByDate(
	ctx context.Context, userID uint, from, to time.Time,
) ([]DailyStudyMinutes, error) {
	return c.svc.SumStudyMinutesByDate(ctx, userID, from, to)
}

// FindActiveUserIDsAndSumStudyMinutesInPeriod は、期間内に学習した利用者と、学習時間の合計を返します。
//
// 概要:
// 認可は呼び出し側が行います。userIDs の利用者だけを対象にします。期間は両端を含みます。
// from・to は日付の部分を日本時間の暦日として扱い、時刻は見ません。
// 現在の日を渡すときは、日本時間にしてから渡します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: 対象の利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - []uint: 学習記録のある利用者の識別子
//   - int: 学習時間の合計（分）
//   - error: 失敗の内容
func (c *Context) FindActiveUserIDsAndSumStudyMinutesInPeriod(
	ctx context.Context, userIDs []uint, from, to time.Time,
) ([]uint, int, error) {
	return c.svc.FindActiveUserIDsAndSumStudyMinutesInPeriod(ctx, userIDs, from, to)
}

// FindActiveUserIDsSince は、since 以降に学習を開始した利用者を返します。
//
// 概要:
// 認可は呼び出し側が行います。利用者では絞り込みません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - since: 起点の時刻。ちょうどの時刻を含む
//
// 戻り値:
//   - []uint: 利用者の識別子
//   - error: 失敗の内容
func (c *Context) FindActiveUserIDsSince(ctx context.Context, since time.Time) ([]uint, error) {
	return c.svc.FindActiveUserIDsSince(ctx, since)
}
