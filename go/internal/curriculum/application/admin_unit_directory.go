package application

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

// FindUnitDetail は、courseID のコースに属する単元の詳細を返します。
//
// 概要:
// 論理削除された問題・選択肢・ヒント・解説は含みません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - courseID: コースの識別子
//   - unitID: 単元の識別子
//
// 戻り値:
//   - UnitDetail: 単元の詳細
//   - bool: 該当が無ければ偽
//   - error: 失敗の内容
func (s *Service) FindUnitDetail(
	ctx context.Context, courseID, unitID uint,
) (UnitDetail, bool, error) {
	row, found, err := infrastructure.FindUnitForDetail(ctx, s.db, courseID, unitID)
	if err != nil {
		return UnitDetail{}, false, fmt.Errorf("単元の詳細の取得に失敗しました: %w", err)
	}
	if !found {
		return UnitDetail{}, false, nil
	}

	questions := make([]QuestionDetail, 0, len(row.Questions))
	for _, q := range row.Questions {
		questions = append(questions, toQuestionDetail(q))
	}

	return UnitDetail{
		ID: row.ID, CourseID: row.CourseID, UnitName: row.UnitName,
		Course: CourseRef{
			ID: row.CourseID, SubjectID: deref(row.SubjectID),
			SubjectName: deref(row.SubjectName), LevelName: row.LevelName,
			LevelNumber: row.LevelNumber,
		},
		Questions: questions,
	}, true, nil
}

func toQuestionDetail(q infrastructure.QuestionRow) QuestionDetail {
	choices := make([]ChoiceDetail, 0, len(q.Choices))
	for _, c := range q.Choices {
		choices = append(choices, ChoiceDetail{
			ID: c.ID, ChoiceNumber: deref(c.ChoiceNumber), Text: deref(c.ChoiceText),
		})
	}
	hints := make([]HintDetail, 0, len(q.Hints))
	for _, h := range q.Hints {
		hints = append(hints, HintDetail{
			ID: h.ID, StepNumber: deref(h.StepNumber), Text: deref(h.HintText),
		})
	}
	explanations := make([]ExplanationDetail, 0, len(q.Explanations))
	for _, e := range q.Explanations {
		explanations = append(explanations, ExplanationDetail{
			ID: e.ID, Text: deref(e.ExplanationText),
		})
	}

	return QuestionDetail{
		ID: q.ID, QuestionText: q.QuestionText, CorrectAnswer: q.CorrectAnswer,
		Choices: choices, Hints: hints, Explanations: explanations,
	}
}
