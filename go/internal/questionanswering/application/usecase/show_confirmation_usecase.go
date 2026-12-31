package usecase

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
)

// 解答確認の問題ごとの状態です。
const (
	statusAnswered   = "answered"
	statusUnanswered = "unanswered"
)

// ShowConfirmationUseCase は、タスクの単元の問題を、解答履歴と突き合わせて返します。
type ShowConfirmationUseCase struct {
	taskUnits application.TaskUnitDirectory
	questions application.QuestionDirectory
	histories repository.QuestionHistoryRepository
}

// NewShowConfirmationUseCase は ShowConfirmationUseCase を返します。
func NewShowConfirmationUseCase(
	taskUnits application.TaskUnitDirectory,
	questions application.QuestionDirectory,
	histories repository.QuestionHistoryRepository,
) *ShowConfirmationUseCase {
	return &ShowConfirmationUseCase{taskUnits: taskUnits, questions: questions, histories: histories}
}

// Execute は、単元のすべての問題の解答の状況を返します。
func (u *ShowConfirmationUseCase) Execute(
	ctx context.Context, q dto.ShowConfirmationQuery,
) ([]dto.ConfirmationItem, error) {
	if err := u.taskUnits.VerifyTaskUnit(ctx, q.TaskID, q.UnitID, q.UserID); err != nil {
		return nil, toAppError(err)
	}
	if q.InputError != nil {
		return nil, q.InputError
	}

	questions, err := u.questions.FindUnitQuestions(ctx, q.UnitID)
	if err != nil {
		return nil, fmt.Errorf("問題の一覧の取得に失敗しました: %w", err)
	}
	histories, err := u.findHistories(ctx, q)
	if err != nil {
		return nil, err
	}
	numbers, err := u.findChoiceNumbers(ctx, histories)
	if err != nil {
		return nil, err
	}

	confirmationItems := make([]dto.ConfirmationItem, 0, len(questions))
	for _, question := range questions {
		confirmationItems = append(
			confirmationItems, toConfirmationItem(question, histories[question.ID], numbers))
	}

	return confirmationItems, nil
}

// findHistories は、指定された問題の解答履歴を、問題の識別子で引けるマップで返します。
// 同じ問題の履歴が複数あれば、後のものが残ります。
func (u *ShowConfirmationUseCase) findHistories(
	ctx context.Context, q dto.ShowConfirmationQuery,
) (map[uint]*entity.QuestionHistory, error) {
	byQuestion := map[uint]*entity.QuestionHistory{}
	if len(q.AnsweredQuestionIDs) == 0 {
		return byQuestion, nil
	}

	histories, err := u.histories.FindByQuestionIDs(
		ctx, q.UserID, q.TaskID, q.UnitID, q.AnsweredQuestionIDs)
	if err != nil {
		return nil, fmt.Errorf("解答履歴の取得に失敗しました: %w", err)
	}
	for _, h := range histories {
		byQuestion[h.QuestionID()] = h
	}

	return byQuestion, nil
}

// findChoiceNumbers は、解答履歴が指す選択肢の番号をまとめて返します。
func (u *ShowConfirmationUseCase) findChoiceNumbers(
	ctx context.Context, histories map[uint]*entity.QuestionHistory,
) (map[uint]*int, error) {
	if len(histories) == 0 {
		return nil, nil
	}

	ids := make([]uint, 0, len(histories))
	for _, h := range histories {
		ids = append(ids, h.QuestionChoiceID())
	}
	numbers, err := u.questions.FindChoiceNumbers(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("選択肢の番号の取得に失敗しました: %w", err)
	}

	return numbers, nil
}

// toConfirmationItem は、h が nil なら未解答の項目を返します。
func toConfirmationItem(
	q application.QuestionRef, h *entity.QuestionHistory, numbers map[uint]*int,
) dto.ConfirmationItem {
	item := dto.ConfirmationItem{
		QuestionID: q.ID, QuestionText: q.QuestionText, Status: statusUnanswered,
	}
	if h == nil {
		return item
	}

	item.Status = statusAnswered
	item.CorrectAnswer = new(q.CorrectAnswer)
	item.IsCorrect = new(h.IsCorrect())
	item.SelectedChoiceNumber = numbers[h.QuestionChoiceID()]
	item.TimeSpentSec = h.TimeSpentSec().Value()

	return item
}
