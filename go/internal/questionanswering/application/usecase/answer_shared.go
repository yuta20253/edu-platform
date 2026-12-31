package usecase

import (
	"context"
	"errors"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

// validatedAnswer は、入力の検証で得た値です。
type validatedAnswer struct {
	timeSpent valueobject.TimeSpentSec
	// choice は、選んだ選択肢の番号と問題の正解です。
	choice application.AnswerUpdateTargetRef
}

// validateAnswer は、解答の登録・更新の入力を検証します。
//
// 概要:
// 失敗はすべてまとめて返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - questions: 問題の参照先
//   - questionID: 問題の識別子
//   - questionChoiceID: 選択肢の識別子
//   - timeSpentSec: 解答にかかった秒数。未指定は nil
//
// 戻り値:
//   - validatedAnswer: 検証した値
//   - error: 失敗の内容
//
// エラー:
//   - 422: 入力の不足、解答時間の範囲外、選択肢が対象外
func validateAnswer(
	ctx context.Context, questions application.QuestionDirectory,
	questionID, questionChoiceID uint, timeSpentSec *int,
) (validatedAnswer, error) {
	var input validatedAnswer
	var failures []error
	var err error
	if input.timeSpent, err = valueobject.NewTimeSpentSec(timeSpentSec); err != nil {
		failures = append(failures, err)
	}
	if questionID == 0 {
		failures = append(failures, domain.ErrQuestionIDRequired)
	}
	if questionChoiceID == 0 {
		failures = append(failures, domain.ErrQuestionChoiceIDRequired)
	}
	if questionID != 0 && questionChoiceID != 0 {
		input.choice, err = questions.FindQuestionForAnswerUpdate(ctx, questionID, questionChoiceID)
		if errors.Is(err, domain.ErrInvalidQuestionChoice) {
			failures = append(failures, err)
		} else if err != nil {
			return validatedAnswer{}, err
		}
	}
	if len(failures) > 0 {
		return validatedAnswer{}, &inputError{errs: failures}
	}

	return input, nil
}

// toAnswerResult は、判定の結果を登録・更新の出力にします。
//
// 引数:
//   - j: 判定の結果
//
// 戻り値:
//   - dto.AnswerResult: 登録・更新の出力
func toAnswerResult(j valueobject.Judgement) dto.AnswerResult {
	return dto.AnswerResult{
		SelectedAnswer: j.SelectedAnswer(),
		CorrectAnswer:  j.CorrectAnswer(),
		IsCorrect:      j.IsCorrect(),
	}
}
