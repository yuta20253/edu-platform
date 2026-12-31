package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// UpdateAnswerUseCase は、解答済みの問題の解答を差し替えて、正誤を判定し直します。
type UpdateAnswerUseCase struct {
	questions   application.QuestionDirectory
	histories   repository.QuestionHistoryRepository
	judgePolicy *service.AnswerJudgePolicy
	db          *gorm.DB
	clock       func() time.Time
}

// NewUpdateAnswerUseCase は UpdateAnswerUseCase を返します。
func NewUpdateAnswerUseCase(
	questions application.QuestionDirectory,
	histories repository.QuestionHistoryRepository,
	judgePolicy *service.AnswerJudgePolicy,
	db *gorm.DB,
	clock func() time.Time,
) *UpdateAnswerUseCase {
	return &UpdateAnswerUseCase{
		questions: questions, histories: histories, judgePolicy: judgePolicy, db: db, clock: clock,
	}
}

// Execute は、操作者の解答履歴を更新します。
//
// 概要:
// 当日の解答件数は変えません。
// タスクと単元の紐づきは確認せず、解答履歴の検索の条件で対象を絞ります。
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
//   - 422: 入力の不備、選択肢が対象外、または解答履歴が無い
func (u *UpdateAnswerUseCase) Execute(
	ctx context.Context, cmd dto.UpdateAnswerCommand,
) (dto.AnswerResult, error) {
	input, err := validateAnswer(
		ctx, u.questions, cmd.QuestionID, cmd.QuestionChoiceID, cmd.TimeSpentSec)
	if err != nil {
		return dto.AnswerResult{}, err
	}
	history, err := u.histories.FindByAnswerKey(
		ctx, cmd.UserID, cmd.TaskID, cmd.UnitID, cmd.QuestionID)
	if errors.Is(err, domain.ErrQuestionHistoryNotFound) {
		return dto.AnswerResult{}, unprocessable(domain.ErrQuestionHistoryNotFound)
	}
	if err != nil {
		return dto.AnswerResult{}, err
	}
	judgement, err := u.reanswer(history, cmd, input)
	if err != nil {
		return dto.AnswerResult{}, err
	}

	err = gormtx.RunInTx(ctx, u.db, func(ctx context.Context, _ *gorm.DB) error {
		return u.histories.Update(ctx, history)
	})
	if err != nil {
		return dto.AnswerResult{}, err
	}

	return toAnswerResult(judgement), nil
}

// reanswer は、正誤を判定して、解答履歴の内容を差し替えます。
//
// 引数:
//   - history: 差し替える解答履歴
//   - cmd: 利用者と対象、解答の内容
//   - input: 検証した値
//
// 戻り値:
//   - valueobject.Judgement: 判定の結果
//   - error: 失敗の内容
func (u *UpdateAnswerUseCase) reanswer(
	history *entity.QuestionHistory, cmd dto.UpdateAnswerCommand, input validatedAnswer,
) (valueobject.Judgement, error) {
	judgement, err := u.judgePolicy.JudgeAnswer(
		input.choice.SelectedChoiceNumber, input.choice.CorrectAnswer)
	if err != nil {
		return judgement, fmt.Errorf("正誤の判定に失敗しました(question_id=%d): %w",
			cmd.QuestionID, err)
	}
	answeredAt, err := valueobject.NewAnsweredAt(u.clock())
	if err != nil {
		return judgement, err
	}

	return judgement, history.Reanswer(
		cmd.QuestionChoiceID, cmd.AnswerText, input.timeSpent, judgement,
		cmd.ExplanationViewed, answeredAt,
	)
}
