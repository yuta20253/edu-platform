// Package questionanswering は、問題の解答を扱う question-answering Context です。
// 現在は、解答の状況と集計を他Contextへ公開する操作を提供します。
package questionanswering

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/rediscounter"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// Context は、question-answering Context の依存関係と公開操作を持ちます。
type Context struct {
	histories    repository.QuestionHistoryRepository
	stats        repository.AnswerStatsRepository
	adminStats   repository.AdminAnswerStatsRepository
	todayCounter repository.TodayAnswerCountRepository

	// 他Contextへの依存。ユースケースが使う
	taskUnits      application.TaskUnitDirectory
	questions      application.QuestionDirectory
	questionCounts application.UnitQuestionCountDirectory
	taskStatuses   application.TaskStatusUpdater
	goalStatuses   application.GoalStatusReevaluator
}

// NewContext は、question-answering Context を組み立てます。
// clock は、当日の解答件数の日付の基準になる現在時刻の取得手段です。
func NewContext(
	db *gorm.DB,
	redisClient *redis.Client,
	clock func() time.Time,
	tasks *taskmanagement.Context,
	curriculumContext *curriculum.Context,
	goals *goalmanagement.Context,
) *Context {
	return &Context{
		histories:    gormrepo.NewQuestionHistoryRepository(db),
		stats:        gormrepo.NewAnswerStatsRepository(db),
		adminStats:   gormrepo.NewAdminAnswerStatsRepository(db),
		todayCounter: rediscounter.NewTodayAnswerCountRepository(redisClient, clock),

		taskUnits:      contextadapter.NewTaskUnitDirectory(tasks),
		questions:      contextadapter.NewQuestionDirectory(curriculumContext),
		questionCounts: contextadapter.NewUnitQuestionCountDirectory(curriculumContext),
		taskStatuses:   contextadapter.NewTaskStatusUpdater(tasks),
		goalStatuses:   contextadapter.NewGoalStatusReevaluator(goals),
	}
}

// FindTodayAnswerCount は、利用者の当日の解答件数を返します。
// 利用者の確認は呼び出し側が行います。
func (c *Context) FindTodayAnswerCount(ctx context.Context, userID uint) (int, error) {
	return c.todayCounter.Find(ctx, userID)
}

// FindStartedUnitIDs は、利用者がタスクで解答した単元の識別子を昇順で返します。
// 所有者の確認は呼び出し側が行います。
func (c *Context) FindStartedUnitIDs(
	ctx context.Context, userID, taskID uint,
) ([]uint, error) {
	ids, err := c.histories.FindStartedUnitIDs(ctx, userID, taskID)
	if err != nil {
		return nil, err
	}

	return ids.Slice(), nil
}
