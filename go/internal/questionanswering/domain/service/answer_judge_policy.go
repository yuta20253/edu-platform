// Package service は、question-answering Context のドメインサービスを提供します。
package service

import (
	"fmt"
	"strconv"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

// AnswerJudgePolicy は、解答の正誤を判定します。
type AnswerJudgePolicy struct{}

// NewAnswerJudgePolicy は AnswerJudgePolicy を返します。
func NewAnswerJudgePolicy() *AnswerJudgePolicy { return &AnswerJudgePolicy{} }

// JudgeAnswer は、選択した選択肢の番号と問題の正解を比べます。
//
// 引数:
//   - selectedChoiceNumber: 選択した選択肢の番号
//   - correctAnswer: 問題の正解
//
// 戻り値:
//   - valueobject.Judgement: 判定の結果
//   - error: 失敗の内容
//
// エラー:
//   - ErrInvalidCorrectAnswer: 正解が整数でない
func (p *AnswerJudgePolicy) JudgeAnswer(
	selectedChoiceNumber int, correctAnswer string,
) (valueobject.Judgement, error) {
	correct, err := strconv.Atoi(correctAnswer)
	if err != nil {
		return valueobject.Judgement{}, fmt.Errorf("%w: %w", domain.ErrInvalidCorrectAnswer, err)
	}

	return valueobject.NewJudgement(selectedChoiceNumber, correct), nil
}
