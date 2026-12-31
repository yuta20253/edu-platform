package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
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
	questions application.QuestionDirectory
	histories repository.QuestionHistoryRepository
	judge     *service.AnswerJudgePolicy
	db        *gorm.DB
	clock     func() time.Time
}

// NewUpdateAnswerUseCase は UpdateAnswerUseCase を返します。
func NewUpdateAnswerUseCase(
	questions application.QuestionDirectory,
	histories repository.QuestionHistoryRepository,
	judge *service.AnswerJudgePolicy,
	db *gorm.DB,
	clock func() time.Time,
) *UpdateAnswerUseCase {
	return &UpdateAnswerUseCase{
		questions: questions, histories: histories, judge: judge, db: db, clock: clock,
	}
}

// Execute は、操作者の解答履歴を更新します。当日の解答件数は変えません。
// タスクと単元の紐づきは確認せず、解答履歴の検索の条件で対象を絞ります。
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
func (u *UpdateAnswerUseCase) reanswer(
	history *entity.QuestionHistory, cmd dto.UpdateAnswerCommand, input validatedAnswer,
) (valueobject.Judgement, error) {
	judgement, err := u.judge.Judge(input.choice.SelectedChoiceNumber, input.choice.CorrectAnswer)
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

func toAnswerResult(j valueobject.Judgement) dto.AnswerResult {
	return dto.AnswerResult{
		SelectedAnswer: j.SelectedAnswer(),
		CorrectAnswer:  j.CorrectAnswer(),
		IsCorrect:      j.IsCorrect(),
	}
}

// toAnswerTargetError は、解答の対象が正しくないエラーを422のApplication Errorにします。
// それ以外はそのまま返します。
func toAnswerTargetError(err error) error {
	switch {
	case errors.Is(err, domain.ErrTaskNotFound):
		return unprocessable(domain.ErrInvalidTask)
	case errors.Is(err, domain.ErrUnitNotFound):
		return unprocessable(domain.ErrInvalidUnit)
	case errors.Is(err, domain.ErrInvalidQuestion):
		return unprocessable(domain.ErrInvalidQuestion)
	case errors.Is(err, domain.ErrInvalidQuestionChoice):
		return unprocessable(domain.ErrInvalidQuestionChoice)
	}

	return err
}

func unprocessable(target error) error {
	return &appError{
		message: target.Error(), status: http.StatusUnprocessableEntity, cause: target,
	}
}

// inputError は、入力の失敗をまとめた422のApplication Errorです。
type inputError struct{ errs []error }

func (e *inputError) Error() string { return strings.Join(e.Messages(), "、") }

func (e *inputError) StatusCode() int { return http.StatusUnprocessableEntity }

func (e *inputError) LogLevel() slog.Level { return slog.LevelInfo }

func (e *inputError) Unwrap() []error { return e.errs }

// Messages は、失敗のメッセージを検証の順に返します。
func (e *inputError) Messages() []string {
	messages := make([]string, 0, len(e.errs))
	for _, err := range e.errs {
		messages = append(messages, err.Error())
	}

	return messages
}
