package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

// 解答の対象の確認で返すエラーです。HTTPのステータスは呼び出し元が決めます。
var (
	// ErrAnswerChoiceNotFound は、選択肢が問題のものでないか、削除済みのエラーです。
	ErrAnswerChoiceNotFound = errors.New("選択肢が見つかりません")
	// ErrAnswerQuestionNotFound は、問題が単元に属さないか、削除済みのエラーです。
	ErrAnswerQuestionNotFound = errors.New("問題が見つかりません")
)

// FindUnitQuestions は、単元の問題を選択肢・ヒント・正解とあわせて返します。
//
// 概要:
// 論理削除された問題・選択肢・ヒントは含みません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitID: 単元の識別子
//
// 戻り値:
//   - []QuestionInfo: 問題の一覧。問題が無ければ空スライス
//   - error: 失敗の内容
func (s *Service) FindUnitQuestions(ctx context.Context, unitID uint) ([]QuestionInfo, error) {
	rows, err := infrastructure.FindQuestionsByUnitID(ctx, s.db, unitID)
	if err != nil {
		return nil, fmt.Errorf("単元の問題一覧の取得に失敗しました: %w", err)
	}
	if len(rows) == 0 {
		return []QuestionInfo{}, nil
	}

	units, err := infrastructure.FindUnitsByIDs(ctx, s.db, []uint{unitID})
	if err != nil {
		return nil, fmt.Errorf("問題の単元の取得に失敗しました: %w", err)
	}
	var courseID uint
	if len(units) > 0 {
		courseID = units[0].CourseID
	}

	questions := make([]QuestionInfo, 0, len(rows))
	for _, r := range rows {
		questions = append(questions, toQuestionInfo(r, courseID))
	}

	return questions, nil
}

func toQuestionInfo(r infrastructure.QuestionRow, courseID uint) QuestionInfo {
	choices := make([]QuestionChoiceInfo, 0, len(r.Choices))
	for _, c := range r.Choices {
		choices = append(choices, QuestionChoiceInfo{
			ID: c.ID, QuestionID: c.QuestionID,
			ChoiceNumber: c.ChoiceNumber, ChoiceText: c.ChoiceText,
		})
	}
	hints := make([]QuestionHintInfo, 0, len(r.Hints))
	for _, h := range r.Hints {
		hints = append(hints, QuestionHintInfo{
			ID: h.ID, QuestionID: h.QuestionID, StepNumber: h.StepNumber, HintText: h.HintText,
		})
	}

	return QuestionInfo{
		ID: r.ID, UnitID: r.UnitID, CourseID: courseID,
		QuestionText: r.QuestionText, CorrectAnswer: r.CorrectAnswer,
		Choices: choices, Hints: hints,
	}
}

// FindChoiceNumbers は、選択肢の識別子ごとの番号を返します。
//
// 概要:
// 論理削除した選択肢も含みます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - ids: 選択肢の識別子の集合
//
// 戻り値:
//   - map[uint]*int: 識別子ごとの番号
//   - error: 失敗の内容
func (s *Service) FindChoiceNumbers(ctx context.Context, ids []uint) (map[uint]*int, error) {
	return infrastructure.FindQuestionChoicesByIDs(ctx, s.db, ids)
}

// selectedChoiceNumber は、問題の削除されていない選択肢の番号を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - questionID: 問題の識別子
//   - questionChoiceID: 選択肢の識別子
//
// 戻り値:
//   - int: 選択肢の番号。番号が無ければ0
//   - error: 失敗の内容
//
// エラー:
//   - ErrAnswerChoiceNotFound: 該当する選択肢が無い
func (s *Service) selectedChoiceNumber(
	ctx context.Context, questionID, questionChoiceID uint,
) (int, error) {
	choice, found, err := infrastructure.FindQuestionChoice(
		ctx, s.db, questionID, questionChoiceID)
	if err != nil {
		return 0, fmt.Errorf("解答の選択肢の確認に失敗しました: %w", err)
	}
	if !found {
		return 0, ErrAnswerChoiceNotFound
	}

	return deref(choice.ChoiceNumber), nil
}

// deref は、p が指す値を返します。
//
// 引数:
//   - p: ポインタ
//
// 戻り値:
//   - T: p が指す値。nil ならゼロ値
func deref[T any](p *T) T {
	if p == nil {
		var zero T

		return zero
	}

	return *p
}

// FindQuestionForAnswer は、解答の登録の対象を確認して、判定に使う値を返します。
//
// 概要:
// 選択肢を先に確かめます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitID: 単元の識別子
//   - questionID: 問題の識別子
//   - questionChoiceID: 選択肢の識別子
//
// 戻り値:
//   - AnswerTargetInfo: 判定に使う値
//   - error: 失敗の内容
//
// エラー:
//   - ErrAnswerChoiceNotFound: 選択肢が問題のものでないか、論理削除されている
//   - ErrAnswerQuestionNotFound: 問題が単元に属さないか、論理削除されている
func (s *Service) FindQuestionForAnswer(
	ctx context.Context, unitID, questionID, questionChoiceID uint,
) (AnswerTargetInfo, error) {
	number, err := s.selectedChoiceNumber(ctx, questionID, questionChoiceID)
	if err != nil {
		return AnswerTargetInfo{}, err
	}

	target, found, err := infrastructure.FindQuestionInUnit(ctx, s.db, unitID, questionID)
	if err != nil {
		return AnswerTargetInfo{}, fmt.Errorf("解答の問題の確認に失敗しました: %w", err)
	}
	if !found {
		return AnswerTargetInfo{}, ErrAnswerQuestionNotFound
	}

	return AnswerTargetInfo{
		CourseID: target.CourseID, SelectedChoiceNumber: number,
		CorrectAnswer: target.CorrectAnswer,
	}, nil
}

// FindQuestionForAnswerUpdate は、解答の更新の判定に使う値を返します。
//
// 概要:
// 解答の履歴が削除済みの問題を指すことがあるため、削除済みの問題も対象にします。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - questionID: 問題の識別子
//   - questionChoiceID: 選択肢の識別子
//
// 戻り値:
//   - AnswerUpdateTargetInfo: 判定に使う値
//   - error: 失敗の内容
//
// エラー:
//   - ErrAnswerChoiceNotFound: 選択肢が問題のものでないか、論理削除されている
//   - ErrAnswerQuestionNotFound: 問題が無い
func (s *Service) FindQuestionForAnswerUpdate(
	ctx context.Context, questionID, questionChoiceID uint,
) (AnswerUpdateTargetInfo, error) {
	number, err := s.selectedChoiceNumber(ctx, questionID, questionChoiceID)
	if err != nil {
		return AnswerUpdateTargetInfo{}, err
	}

	question, found, err := infrastructure.FindQuestionIncludingDeleted(ctx, s.db, questionID)
	if err != nil {
		return AnswerUpdateTargetInfo{}, fmt.Errorf("解答の問題の取得に失敗しました: %w", err)
	}
	if !found {
		return AnswerUpdateTargetInfo{}, ErrAnswerQuestionNotFound
	}

	return AnswerUpdateTargetInfo{
		SelectedChoiceNumber: number, CorrectAnswer: question.CorrectAnswer,
	}, nil
}
