package usecase

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// SubmitTaskUseCase は、タスクを提出して、タスクと目標の状態を更新します。
type SubmitTaskUseCase struct {
	taskUnits      application.TaskUnitDirectory
	questionCounts application.UnitQuestionCountDirectory
	histories      repository.QuestionHistoryRepository
	policy         *service.TaskCompletionPolicy
	taskStatuses   application.TaskStatusUpdater
	goalStatuses   application.GoalStatusReevaluator
	db             *gorm.DB
}

// NewSubmitTaskUseCase は SubmitTaskUseCase を返します。
func NewSubmitTaskUseCase(
	taskUnits application.TaskUnitDirectory,
	questionCounts application.UnitQuestionCountDirectory,
	histories repository.QuestionHistoryRepository,
	policy *service.TaskCompletionPolicy,
	taskStatuses application.TaskStatusUpdater,
	goalStatuses application.GoalStatusReevaluator,
	db *gorm.DB,
) *SubmitTaskUseCase {
	return &SubmitTaskUseCase{
		taskUnits: taskUnits, questionCounts: questionCounts, histories: histories,
		policy: policy, taskStatuses: taskStatuses, goalStatuses: goalStatuses, db: db,
	}
}

// Execute は、解答の状況からタスクの状態を判定し、タスクと目標を更新します。
//
// 概要:
// タスクの更新と目標の再評価を1つのトランザクションで行います。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cmd: 利用者と対象、解答の内容
//
// 戻り値:
//   - dto.SubmissionResult: 判定したタスクの状態
//   - error: 失敗の内容
//
// エラー:
//   - 404 / ErrTaskNotFound: タスクが無い
//   - 404 / ErrGoalNotFound: 目標が無い
func (u *SubmitTaskUseCase) Execute(
	ctx context.Context, cmd dto.SubmitTaskCommand,
) (dto.SubmissionResult, error) {
	task, err := u.taskUnits.FindTask(ctx, cmd.TaskID, cmd.UserID)
	if err != nil {
		return dto.SubmissionResult{}, toAppError(err)
	}
	// タスクの状態を更新する前に、目標の有無を確かめる
	if task.GoalID == nil {
		return dto.SubmissionResult{}, goalNotFound(domain.ErrGoalNotFound)
	}
	progress, err := u.decide(ctx, cmd, task.AlreadyCompleted)
	if err != nil {
		return dto.SubmissionResult{}, err
	}

	err = gormtx.RunInTx(ctx, u.db, func(ctx context.Context, _ *gorm.DB) error {
		updateErr := u.taskStatuses.UpdateTaskStatus(ctx, cmd.TaskID, progress)
		if updateErr != nil {
			return updateErr
		}

		return u.goalStatuses.ReevaluateGoalStatus(ctx, *task.GoalID)
	})
	if errors.Is(err, domain.ErrGoalNotFound) {
		return dto.SubmissionResult{}, goalNotFound(err)
	}
	if err != nil {
		return dto.SubmissionResult{}, err
	}

	return dto.SubmissionResult{Status: progress.String()}, nil
}

// decide は、対象の問題数と解答済みの件数から、タスクのあるべき状態を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cmd: 利用者と対象、解答の内容
//   - alreadyCompleted: タスクが完了済みか
//
// 戻り値:
//   - valueobject.TaskProgress: タスクのあるべき状態
//   - error: 失敗の内容
func (u *SubmitTaskUseCase) decide(
	ctx context.Context, cmd dto.SubmitTaskCommand, alreadyCompleted bool,
) (valueobject.TaskProgress, error) {
	unitIDs, err := u.taskUnits.FindTaskUnitIDs(ctx, cmd.TaskID)
	if err != nil {
		return 0, fmt.Errorf("タスクの単元の取得に失敗しました: %w", err)
	}
	total, err := u.questionCounts.CountQuestions(ctx, unitIDs)
	if err != nil {
		return 0, fmt.Errorf("対象の問題数の取得に失敗しました: %w", err)
	}
	answered, err := u.histories.CountAnsweredByTask(ctx, cmd.UserID, cmd.TaskID)
	if err != nil {
		return 0, fmt.Errorf("解答済みの件数の取得に失敗しました: %w", err)
	}

	return u.policy.Decide(alreadyCompleted, answered, total), nil
}

// goalNotFound は、目標が無いことを表す404のApplication Errorを返します。
//
// 引数:
//   - cause: 原因のエラー
//
// 戻り値:
//   - error: 失敗の内容
func goalNotFound(cause error) error {
	return &appError{
		message: domain.ErrGoalNotFound.Error(), status: http.StatusNotFound, cause: cause,
	}
}
