package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// CreateAnswerUseCase は、問題への解答を登録して、正誤を判定します。
type CreateAnswerUseCase struct {
	taskUnits   application.TaskUnitDirectory
	questions   application.QuestionDirectory
	histories   repository.QuestionHistoryRepository
	counter     repository.TodayAnswerCountRepository
	judgePolicy *service.AnswerJudgePolicy
	db          *gorm.DB
	clock       func() time.Time
	logger      *slog.Logger
}

// NewCreateAnswerUseCase は CreateAnswerUseCase を返します。
func NewCreateAnswerUseCase(
	taskUnits application.TaskUnitDirectory,
	questions application.QuestionDirectory,
	histories repository.QuestionHistoryRepository,
	counter repository.TodayAnswerCountRepository,
	judgePolicy *service.AnswerJudgePolicy,
	db *gorm.DB,
	clock func() time.Time,
	logger *slog.Logger,
) *CreateAnswerUseCase {
	return &CreateAnswerUseCase{
		taskUnits: taskUnits, questions: questions, histories: histories, counter: counter,
		judgePolicy: judgePolicy, db: db, clock: clock, logger: logger,
	}
}

// Execute は、解答を保存して、当日の解答件数を加算します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - cmd: 利用者と対象、解答の内容
//
// 戻り値:
//   - dto.AnswerResult: 判定の結果
//   - error: 失敗の内容
//
// エラー:
//   - 422: 入力の不備、またはタスク・単元・問題・選択肢が対象外
func (u *CreateAnswerUseCase) Execute(
	ctx context.Context, cmd dto.CreateAnswerCommand,
) (dto.AnswerResult, error) {
	input, err := validateAnswer(
		ctx, u.questions, cmd.QuestionID, cmd.QuestionChoiceID, cmd.TimeSpentSec)
	if err != nil {
		return dto.AnswerResult{}, err
	}
	history, judgement, err := u.newHistory(ctx, cmd, input.timeSpent)
	if err != nil {
		return dto.AnswerResult{}, err
	}

	err = gormtx.RunInTx(ctx, u.db, func(ctx context.Context, _ *gorm.DB) error {
		return u.histories.Create(ctx, history)
	})
	if err != nil {
		return dto.AnswerResult{}, err
	}

	// 解答は保存済みのため、切断されても加算し、加算の失敗は利用者に返さない
	if err := u.counter.Increment(context.WithoutCancel(ctx), cmd.UserID); err != nil {
		u.logger.ErrorContext(ctx, "当日の解答件数の加算に失敗しました",
			"user_id", cmd.UserID, "error", err)
	}

	return toAnswerResult(judgement), nil
}

// newHistory は、対象を確認して正誤を判定し、保存する解答履歴を返します。
func (u *CreateAnswerUseCase) newHistory(
	ctx context.Context, cmd dto.CreateAnswerCommand, timeSpent valueobject.TimeSpentSec,
) (*entity.QuestionHistory, valueobject.Judgement, error) {
	var emptyJudgement valueobject.Judgement
	err := u.taskUnits.VerifyTaskUnit(ctx, cmd.TaskID, cmd.UnitID, cmd.UserID)
	if err != nil {
		return nil, emptyJudgement, toAnswerTargetError(err)
	}
	target, err := u.questions.FindQuestionForAnswer(
		ctx, cmd.UnitID, cmd.QuestionID, cmd.QuestionChoiceID)
	if err != nil {
		return nil, emptyJudgement, toAnswerTargetError(err)
	}
	judgement, err := u.judgePolicy.JudgeAnswer(target.SelectedChoiceNumber, target.CorrectAnswer)
	if err != nil {
		return nil, emptyJudgement, fmt.Errorf("正誤の判定に失敗しました(question_id=%d): %w",
			cmd.QuestionID, err)
	}
	answeredAt, err := valueobject.NewAnsweredAt(u.clock())
	if err != nil {
		return nil, emptyJudgement, err
	}
	history, err := entity.NewQuestionHistory(
		cmd.UserID, cmd.TaskID, target.CourseID, cmd.UnitID, cmd.QuestionID,
		cmd.QuestionChoiceID, cmd.AnswerText, timeSpent, judgement,
		cmd.ExplanationViewed, answeredAt,
	)

	return history, judgement, err
}
