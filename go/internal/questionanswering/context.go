// Package questionanswering は、問題の解答を扱う question-answering Context です。
// 生徒向けの解答と提出の操作と、解答の状況と集計を他Contextへ公開する操作を提供します。
package questionanswering

import (
	"context"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/rediscounter"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// Context は、question-answering Context の依存関係と公開操作を持ちます。
type Context struct {
	histories    repository.QuestionHistoryRepository
	stats        repository.AnswerStatsRepository
	adminStats   repository.AdminAnswerStatsRepository
	todayCounter repository.TodayAnswerCountRepository

	handlers presentation.Handlers
}

// NewContext は、question-answering Context を組み立てます。
// clock は、解答日時と当日の解答件数の日付の基準になる現在時刻の取得手段です。
func NewContext(
	db *gorm.DB,
	logger *slog.Logger,
	redisClient *redis.Client,
	clock func() time.Time,
	tasks *taskmanagement.Context,
	curriculumContext *curriculum.Context,
	goals *goalmanagement.Context,
) *Context {
	histories := gormrepo.NewQuestionHistoryRepository(db)
	todayCounter := rediscounter.NewTodayAnswerCountRepository(redisClient, clock)

	taskUnits := contextadapter.NewTaskUnitDirectory(tasks)
	questions := contextadapter.NewQuestionDirectory(curriculumContext)
	judgePolicy := service.NewAnswerJudgePolicy()

	listQuestions := usecase.NewListQuestionsUseCase(taskUnits, questions, histories)
	showConfirmation := usecase.NewShowConfirmationUseCase(taskUnits, questions, histories)
	createAnswer := usecase.NewCreateAnswerUseCase(
		taskUnits, questions, histories, todayCounter, judgePolicy, db, clock, logger)
	updateAnswer := usecase.NewUpdateAnswerUseCase(questions, histories, judgePolicy, db, clock)
	submitTask := usecase.NewSubmitTaskUseCase(
		taskUnits, contextadapter.NewUnitQuestionCountDirectory(curriculumContext), histories,
		service.NewTaskCompletionPolicy(), contextadapter.NewTaskStatusUpdater(tasks),
		contextadapter.NewGoalStatusReevaluator(goals), db,
	)

	return &Context{
		histories:    histories,
		stats:        gormrepo.NewAnswerStatsRepository(db),
		adminStats:   gormrepo.NewAdminAnswerStatsRepository(db),
		todayCounter: todayCounter,
		handlers: presentation.Handlers{
			Question:     handler.NewQuestionHandler(listQuestions),
			Confirmation: handler.NewConfirmationHandler(showConfirmation),
			Answer:       handler.NewAnswerHandler(createAnswer, updateAnswer),
			Submission:   handler.NewSubmissionHandler(submitTask),
		},
	}
}

// RegisterRoutes は、question-answering のエンドポイントを rg（/api/v1のグループ）へ登録します。
//
// 引数:
//   - rg: 登録先のグループ
//   - auth: 認証Middleware
//   - requireStudent: student ロールの確認Middleware
func (c *Context) RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	requireStudent gin.HandlerFunc,
) {
	presentation.RegisterRoutes(rg, auth, requireStudent, c.handlers)
}

// FindTodayAnswerCount は、利用者の当日の解答件数を返します。
//
// 概要:
// 利用者の確認は呼び出し側が行います。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - int: 当日の解答件数
//   - error: 失敗の内容
func (c *Context) FindTodayAnswerCount(ctx context.Context, userID uint) (int, error) {
	return c.todayCounter.Find(ctx, userID)
}

// FindStartedUnitIDs は、利用者がタスクで解答した単元の識別子を昇順で返します。
//
// 概要:
// 所有者の確認は呼び出し側が行います。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - taskID: タスクの識別子
//
// 戻り値:
//   - []uint: 単元の識別子の一覧
//   - error: 失敗の内容
func (c *Context) FindStartedUnitIDs(
	ctx context.Context, userID, taskID uint,
) ([]uint, error) {
	ids, err := c.histories.FindStartedUnitIDs(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}

	return ids.Slice(), nil
}
