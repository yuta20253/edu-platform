package entity_test

import (
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

func timeSpent(t *testing.T, sec int) valueobject.TimeSpentSec {
	t.Helper()

	v, err := valueobject.NewTimeSpentSec(&sec)
	if err != nil {
		t.Fatalf("NewTimeSpentSec() error = %v", err)
	}

	return v
}

func answeredAt(t *testing.T, day int) valueobject.AnsweredAt {
	t.Helper()

	v, err := valueobject.NewAnsweredAt(time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("NewAnsweredAt() error = %v", err)
	}

	return v
}

// newHistory は、識別子を ids の順（利用者・タスク・コース・単元・問題・選択肢）で指定して作ります。
func newHistory(t *testing.T, ids [6]uint, text *string) (*entity.QuestionHistory, error) {
	t.Helper()

	return entity.NewQuestionHistory(
		ids[0], ids[1], ids[2], ids[3], ids[4], ids[5], text,
		timeSpent(t, 10), valueobject.NewJudgement(1, 1), true, answeredAt(t, 1),
	)
}

func TestNewQuestionHistory(t *testing.T) {
	ids := [6]uint{1, 2, 3, 4, 5, 6}

	for name, text := range map[string]*string{"テキストあり": new("解答"), "テキストなし": nil} {
		t.Run(name, func(t *testing.T) {
			h, err := newHistory(t, ids, text)
			if err != nil {
				t.Fatalf("NewQuestionHistory() error = %v", err)
			}
			got := [6]uint{
				h.UserID(), h.TaskID(), h.CourseID(), h.UnitID(), h.QuestionID(),
				h.QuestionChoiceID(),
			}
			if got != ids || h.ID() != 0 {
				t.Errorf("識別子 = %v, id = %d, want %v, 0", got, h.ID(), ids)
			}
			if (h.AnswerText() == nil) != (text == nil) ||
				text != nil && *h.AnswerText() != *text {
				t.Errorf("AnswerText() = %v, want %v", h.AnswerText(), text)
			}
			if *h.TimeSpentSec().Value() != 10 || !h.IsCorrect() || !h.ExplanationViewed() ||
				h.AnsweredAt() != answeredAt(t, 1) {
				t.Errorf("内容が指定と異なります: %+v", h)
			}
		})
	}
}

func TestNewQuestionHistory_識別子が0(t *testing.T) {
	names := []string{"利用者", "タスク", "コース", "単元", "問題", "選択肢"}

	for i, name := range names {
		t.Run(name, func(t *testing.T) {
			ids := [6]uint{1, 2, 3, 4, 5, 6}
			ids[i] = 0

			if h, err := newHistory(t, ids, nil); err == nil || h != nil {
				t.Errorf("NewQuestionHistory() = %v, %v, want エラー", h, err)
			}
		})
	}
}

func TestQuestionHistory_Reanswer(t *testing.T) {
	h := entity.ReconstructQuestionHistory(
		9, 1, 2, 3, 4, 5, 6, new("前"), timeSpent(t, 10), true, true, answeredAt(t, 1))

	err := h.Reanswer(
		7, new("後"), timeSpent(t, 20), valueobject.NewJudgement(1, 2), false, answeredAt(t, 2))
	if err != nil {
		t.Fatalf("Reanswer() error = %v", err)
	}
	if h.QuestionChoiceID() != 7 || *h.AnswerText() != "後" || *h.TimeSpentSec().Value() != 20 ||
		h.IsCorrect() || h.ExplanationViewed() {
		t.Errorf("解答の内容が差し替わっていません: %+v", h)
	}
	if h.AnsweredAt() != answeredAt(t, 2) {
		t.Errorf("AnsweredAt() = %v, 初回の値が残っています", h.AnsweredAt().Value())
	}
	if h.ID() != 9 || h.UserID() != 1 || h.CourseID() != 3 || h.QuestionID() != 5 {
		t.Errorf("識別子が変わっています: %+v", h)
	}

	t.Run("選択肢が0ならエラーで何も変えない", func(t *testing.T) {
		err := h.Reanswer(
			0, nil, timeSpent(t, 1), valueobject.NewJudgement(1, 1), true, answeredAt(t, 3))
		if err == nil {
			t.Fatal("Reanswer() error = nil, want error")
		}
		if h.QuestionChoiceID() != 7 || h.AnsweredAt() != answeredAt(t, 2) {
			t.Errorf("内容が変わっています: %+v", h)
		}
	})
}
