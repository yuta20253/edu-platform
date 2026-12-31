package contextadapter

import (
	"context"
	"errors"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
)

// QuestionDirectory は、curriculum の公開操作で問題を参照します。
type QuestionDirectory struct {
	curriculum *curriculum.Context
}

// NewQuestionDirectory は QuestionDirectory を返します。
func NewQuestionDirectory(curriculumContext *curriculum.Context) *QuestionDirectory {
	return &QuestionDirectory{curriculum: curriculumContext}
}

// FindUnitQuestions は、単元の問題を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitID: 単元の識別子
//
// 戻り値:
//   - []application.QuestionRef: 問題の一覧
//   - error: 失敗の内容
func (d *QuestionDirectory) FindUnitQuestions(
	ctx context.Context, unitID uint,
) ([]application.QuestionRef, error) {
	questions, err := d.curriculum.FindUnitQuestions(ctx, unitID)
	if err != nil {
		return nil, questionError(err)
	}

	refs := make([]application.QuestionRef, 0, len(questions))
	for _, q := range questions {
		refs = append(refs, toQuestionRef(q))
	}

	return refs, nil
}

// FindQuestionForAnswer は、解答の登録の対象を確認して返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitID: 単元の識別子
//   - questionID: 問題の識別子
//   - questionChoiceID: 選択肢の識別子
//
// 戻り値:
//   - application.AnswerTargetRef: 解答の対象
//   - error: 失敗の内容
//
// エラー:
//   - ErrInvalidQuestion: 問題が対象外
//   - ErrInvalidQuestionChoice: 選択肢が対象外
func (d *QuestionDirectory) FindQuestionForAnswer(
	ctx context.Context, unitID, questionID, questionChoiceID uint,
) (application.AnswerTargetRef, error) {
	target, err := d.curriculum.FindQuestionForAnswer(ctx, unitID, questionID, questionChoiceID)
	if err != nil {
		return application.AnswerTargetRef{}, questionError(err)
	}

	return application.AnswerTargetRef{
		CourseID: target.CourseID, SelectedChoiceNumber: target.SelectedChoiceNumber,
		CorrectAnswer: target.CorrectAnswer,
	}, nil
}

// FindQuestionForAnswerUpdate は、解答の更新の対象を確認して返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - questionID: 問題の識別子
//   - questionChoiceID: 選択肢の識別子
//
// 戻り値:
//   - application.AnswerUpdateTargetRef: 解答の対象
//   - error: 失敗の内容
//
// エラー:
//   - ErrInvalidQuestion: 問題が対象外
//   - ErrInvalidQuestionChoice: 選択肢が対象外
func (d *QuestionDirectory) FindQuestionForAnswerUpdate(
	ctx context.Context, questionID, questionChoiceID uint,
) (application.AnswerUpdateTargetRef, error) {
	target, err := d.curriculum.FindQuestionForAnswerUpdate(ctx, questionID, questionChoiceID)
	if err != nil {
		return application.AnswerUpdateTargetRef{}, questionError(err)
	}

	return application.AnswerUpdateTargetRef{
		SelectedChoiceNumber: target.SelectedChoiceNumber, CorrectAnswer: target.CorrectAnswer,
	}, nil
}

// FindChoiceNumbers は、選択肢の識別子ごとの番号を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - questionChoiceIDs: 選択肢の識別子の一覧
//
// 戻り値:
//   - map[uint]*int: 識別子ごとの番号
//   - error: 失敗の内容
func (d *QuestionDirectory) FindChoiceNumbers(
	ctx context.Context, questionChoiceIDs []uint,
) (map[uint]*int, error) {
	numbers, err := d.curriculum.FindChoiceNumbers(ctx, questionChoiceIDs)
	if err != nil {
		return nil, questionError(err)
	}

	return numbers, nil
}

func toQuestionRef(q curriculum.QuestionInfo) application.QuestionRef {
	hints := make([]application.QuestionHintRef, 0, len(q.Hints))
	for _, h := range q.Hints {
		hints = append(hints, application.QuestionHintRef{
			ID: h.ID, QuestionID: h.QuestionID, StepNumber: h.StepNumber, HintText: h.HintText,
		})
	}
	choices := make([]application.QuestionChoiceRef, 0, len(q.Choices))
	for _, c := range q.Choices {
		choices = append(choices, application.QuestionChoiceRef{
			ID: c.ID, QuestionID: c.QuestionID,
			ChoiceNumber: c.ChoiceNumber, ChoiceText: c.ChoiceText,
		})
	}

	return application.QuestionRef{
		ID: q.ID, UnitID: q.UnitID, CourseID: q.CourseID,
		QuestionText: q.QuestionText, CorrectAnswer: q.CorrectAnswer,
		Hints: hints, Choices: choices,
	}
}

// questionError は、curriculum のエラーを本Contextのエラーにします。
//
// 引数:
//   - err: 変換するエラー
//
// 戻り値:
//   - error: 失敗の内容
func questionError(err error) error {
	switch {
	case errors.Is(err, curriculum.ErrAnswerChoiceNotFound):
		return domain.ErrInvalidQuestionChoice
	case errors.Is(err, curriculum.ErrAnswerQuestionNotFound):
		return domain.ErrInvalidQuestion
	default:
		return fmt.Errorf("問題の参照に失敗しました: %w", err)
	}
}
