package usecase

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
)

// ListQuestionsUseCase は、タスクの単元の問題の一覧を、解答済みかとあわせて返します。
type ListQuestionsUseCase struct {
	taskUnits application.TaskUnitDirectory
	questions application.QuestionDirectory
	histories repository.QuestionHistoryRepository
}

// NewListQuestionsUseCase は ListQuestionsUseCase を返します。
func NewListQuestionsUseCase(
	taskUnits application.TaskUnitDirectory,
	questions application.QuestionDirectory,
	histories repository.QuestionHistoryRepository,
) *ListQuestionsUseCase {
	return &ListQuestionsUseCase{taskUnits: taskUnits, questions: questions, histories: histories}
}

// Execute は、問題の一覧を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - q: 利用者と対象の指定
//
// 戻り値:
//   - []dto.QuestionListItem: 問題の一覧。問題が無い場合は空のスライス
//   - error: 失敗の内容
//
// エラー:
//   - 404 / ErrTaskNotFound: タスクが無い
//   - 404 / ErrUnitNotFound: 単元が紐づいていない
func (u *ListQuestionsUseCase) Execute(
	ctx context.Context, q dto.ListQuestionsQuery,
) ([]dto.QuestionListItem, error) {
	if err := u.taskUnits.VerifyTaskUnit(ctx, q.TaskID, q.UnitID, q.UserID); err != nil {
		return nil, toAppError(err)
	}

	questions, err := u.questions.FindUnitQuestions(ctx, q.UnitID)
	if err != nil {
		return nil, fmt.Errorf("問題の一覧の取得に失敗しました: %w", err)
	}
	answered, err := u.histories.FindAnsweredQuestionIDs(ctx, q.UserID, q.TaskID, q.UnitID)
	if err != nil {
		return nil, fmt.Errorf("解答済みの問題の取得に失敗しました: %w", err)
	}

	questionItems := make([]dto.QuestionListItem, 0, len(questions))
	for _, question := range questions {
		_, done := answered[question.ID]
		questionItems = append(questionItems, toQuestionListItem(question, done))
	}

	return questionItems, nil
}

func toQuestionListItem(q application.QuestionRef, answered bool) dto.QuestionListItem {
	hints := make([]dto.QuestionHintItem, 0, len(q.Hints))
	for _, h := range q.Hints {
		hints = append(hints, dto.QuestionHintItem{
			ID: h.ID, QuestionID: h.QuestionID, StepNumber: h.StepNumber, HintText: h.HintText,
		})
	}
	choices := make([]dto.QuestionChoiceItem, 0, len(q.Choices))
	for _, c := range q.Choices {
		choices = append(choices, dto.QuestionChoiceItem{
			ID: c.ID, QuestionID: c.QuestionID,
			ChoiceNumber: c.ChoiceNumber, ChoiceText: c.ChoiceText,
		})
	}

	return dto.QuestionListItem{
		ID: q.ID, UnitID: q.UnitID, CourseID: q.CourseID, QuestionText: q.QuestionText,
		Answered: answered, Hints: hints, Choices: choices,
	}
}
