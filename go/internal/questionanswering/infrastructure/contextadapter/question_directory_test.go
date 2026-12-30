package contextadapter_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

var _ application.QuestionDirectory = (*contextadapter.QuestionDirectory)(nil)

func (e env) question(t *testing.T, unitID uint) (questionID, choiceID uint) {
	t.Helper()

	questionID = e.insert(t, testdb.Questions, map[string]any{
		"unit_id": unitID, "question_text": "問題", "correct_answer": "2",
	})
	choiceID = e.insert(t, testdb.QuestionChoices, map[string]any{
		"question_id": questionID, "choice_number": 3, "choice_text": "選択肢",
	})

	return questionID, choiceID
}

func TestQuestionDirectory(t *testing.T) {
	e := newEnv(t)
	directory := contextadapter.NewQuestionDirectory(curriculum.NewContext(e.tx, nil))
	questionID, choiceID := e.question(t, e.unitID)
	hintID := e.insert(t, testdb.QuestionHints, map[string]any{
		"question_id": questionID, "step_number": 1, "hint_text": "ヒント",
	})

	t.Run("問題の一覧を変換する", func(t *testing.T) {
		got, err := directory.FindUnitQuestions(t.Context(), e.unitID)
		if err != nil || len(got) != 1 || len(got[0].Choices) != 1 || len(got[0].Hints) != 1 {
			t.Fatalf("FindUnitQuestions() = %+v, %v", got, err)
		}
		q, c, h := got[0], got[0].Choices[0], got[0].Hints[0]
		if q.ID != questionID || q.UnitID != e.unitID || q.CourseID != e.courseID ||
			q.QuestionText != "問題" || q.CorrectAnswer != "2" {
			t.Errorf("問題 = %+v", q)
		}
		if c.ID != choiceID || c.QuestionID != questionID || *c.ChoiceNumber != 3 ||
			*c.ChoiceText != "選択肢" {
			t.Errorf("選択肢 = %+v", c)
		}
		if h.ID != hintID || h.QuestionID != questionID || *h.StepNumber != 1 ||
			*h.HintText != "ヒント" {
			t.Errorf("ヒント = %+v", h)
		}
	})

	t.Run("判定に使う値を変換する", func(t *testing.T) {
		got, err := directory.FindQuestionForAnswer(t.Context(), e.unitID, questionID, choiceID)
		want := application.AnswerTargetRef{
			CourseID: e.courseID, SelectedChoiceNumber: 3, CorrectAnswer: "2",
		}
		if err != nil || got != want {
			t.Errorf("FindQuestionForAnswer() = %+v, %v, want %+v", got, err, want)
		}
		update, err := directory.FindQuestionForAnswerUpdate(t.Context(), questionID, choiceID)
		wantUpdate := application.AnswerUpdateTargetRef{
			SelectedChoiceNumber: 3, CorrectAnswer: "2",
		}
		if err != nil || update != wantUpdate {
			t.Errorf("FindQuestionForAnswerUpdate() = %+v, %v", update, err)
		}
	})

	t.Run("削除済みの問題は一覧に含めない", func(t *testing.T) {
		err := e.tx.Exec("UPDATE questions SET deleted_at = ? WHERE id = ?",
			time.Now().UTC(), questionID).Error
		if err != nil {
			t.Fatalf("論理削除に失敗しました: %v", err)
		}
		got, err := directory.FindUnitQuestions(t.Context(), e.unitID)
		if err != nil || len(got) != 0 {
			t.Errorf("FindUnitQuestions() = %+v, %v, want 空", got, err)
		}
	})
}

func TestQuestionDirectory_FindChoiceNumbers(t *testing.T) {
	e := newEnv(t)
	directory := contextadapter.NewQuestionDirectory(curriculum.NewContext(e.tx, nil))
	_, choiceID := e.question(t, e.unitID)

	t.Run("委譲する", func(t *testing.T) {
		got, err := directory.FindChoiceNumbers(t.Context(), []uint{choiceID})
		if err != nil || len(got) != 1 || got[choiceID] == nil || *got[choiceID] != 3 {
			t.Errorf("FindChoiceNumbers() = %v, %v", got, err)
		}
	})

	t.Run("失敗を返す", func(t *testing.T) {
		_, err := directory.FindChoiceNumbers(canceled(), []uint{choiceID})
		if !errors.Is(err, context.Canceled) ||
			!strings.HasPrefix(err.Error(), "問題の参照に失敗しました") {
			t.Errorf("FindChoiceNumbers() error = %v, want ラップした context.Canceled", err)
		}
	})
}

func TestQuestionDirectory_エラー(t *testing.T) {
	e := newEnv(t)
	directory := contextadapter.NewQuestionDirectory(curriculum.NewContext(e.tx, nil))
	questionID, choiceID := e.question(t, e.unitID)

	t.Run("相手のエラーを変換する", func(t *testing.T) {
		_, err := directory.FindQuestionForAnswer(t.Context(), e.unit(t), questionID, choiceID)
		if !errors.Is(err, domain.ErrInvalidQuestion) {
			t.Errorf("単元が違う error = %v, want ErrInvalidQuestion", err)
		}
		_, err = directory.FindQuestionForAnswer(t.Context(), e.unitID, questionID, choiceID+1)
		if !errors.Is(err, domain.ErrInvalidQuestionChoice) {
			t.Errorf("選択肢が違う error = %v, want ErrInvalidQuestionChoice", err)
		}
		_, err = directory.FindQuestionForAnswerUpdate(t.Context(), questionID, choiceID+1)
		if !errors.Is(err, domain.ErrInvalidQuestionChoice) {
			t.Errorf("更新の選択肢が違う error = %v, want ErrInvalidQuestionChoice", err)
		}
	})

	t.Run("その他の失敗を返す", func(t *testing.T) {
		if _, err := directory.FindUnitQuestions(canceled(), e.unitID); err == nil {
			t.Error("FindUnitQuestions() error = nil, want error")
		}
		_, err := directory.FindQuestionForAnswer(canceled(), e.unitID, questionID, choiceID)
		if err == nil || errors.Is(err, domain.ErrInvalidQuestion) {
			t.Errorf("FindQuestionForAnswer() error = %v", err)
		}
		_, err = directory.FindQuestionForAnswerUpdate(canceled(), questionID, choiceID)
		if err == nil {
			t.Error("FindQuestionForAnswerUpdate() error = nil, want error")
		}
	})
}
