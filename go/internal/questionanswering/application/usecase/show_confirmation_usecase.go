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
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - q: 利用者と対象の指定
//
// 戻り値:
//   - []dto.ConfirmationItem: 問題ごとの解答の状況
//   - error: 失敗の内容
//
// エラー:
//   - 404 / ErrTaskNotFound: タスクが無い
//   - 404 / ErrUnitNotFound: 単元が紐づいていない
//   - q.InputError: 指定されていれば、対象の確認の後にそのまま返す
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
//
// 概要:
// 同じ問題の履歴が複数あれば、後のものが残ります。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - q: 利用者と対象の指定
//
// 戻り値:
//   - map[uint]*entity.QuestionHistory: 問題の識別子ごとの解答履歴
//   - error: 失敗の内容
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
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - histories: 問題の識別子ごとの解答履歴
//
// 戻り値:
//   - map[uint]*int: 選択肢の識別子ごとの番号
//   - error: 失敗の内容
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

// toConfirmationItem は、問題と解答履歴から、解答の状況の項目を組み立てます。
//
// 引数:
//   - q: 問題
//   - h: 解答履歴。nil なら未解答の項目にします
//   - numbers: 選択肢の識別子ごとの番号
//
// 戻り値:
//   - dto.ConfirmationItem: 解答の状況の項目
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
