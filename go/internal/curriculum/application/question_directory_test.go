package application_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// questionFixture は、first の単元に、有効な問題と削除済みの問題を持つデータです。
type questionFixture struct {
	unitFixture
	question, other, deleted           uint
	choice, deletedChoice              uint // question の選択肢
	otherChoice, deletedQuestionChoice uint
	hint                               uint
}

func newQuestionFixture(t *testing.T) questionFixture {
	t.Helper()

	f := questionFixture{unitFixture: newUnitFixture(t)}
	f.question = insertQuestion(t, f.tx, f.first, map[string]any{
		"question_text": "問1", "correct_answer": "2",
	})
	f.other = insertQuestion(t, f.tx, f.first)
	f.deleted = insertQuestion(t, f.tx, f.first, deletedNow())
	f.choice = insertChoice(t, f.tx, f.question, 1)
	f.deletedChoice = insertChoice(t, f.tx, f.question, 2, deletedNow())
	f.otherChoice = insertChoice(t, f.tx, f.other, 3)
	f.deletedQuestionChoice = insertChoice(t, f.tx, f.deleted, 4)
	f.hint = insertHint(t, f.tx, f.question, 1)
	insertHint(t, f.tx, f.question, 2, deletedNow())

	return f
}

func (f questionFixture) questions(t *testing.T) map[uint]application.QuestionInfo {
	t.Helper()

	got, err := f.svc.FindUnitQuestions(t.Context(), f.first)
	if err != nil {
		t.Fatalf("FindUnitQuestions() error = %v", err)
	}
	byID := map[uint]application.QuestionInfo{}
	for _, q := range got {
		byID[q.ID] = q
	}

	return byID
}

func TestFindUnitQuestions(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("問題に選択肢・ヒント・正解が含まれること", func(t *testing.T) {
		q := f.questions(t)[f.question]
		if q.UnitID != f.first || q.CourseID != f.course || q.QuestionText != "問1" ||
			q.CorrectAnswer != "2" || len(q.Choices) != 1 || len(q.Hints) != 1 {
			t.Fatalf("問題 = %+v", q)
		}
		c, h := q.Choices[0], q.Hints[0]
		if c.ID != f.choice || c.QuestionID != f.question || c.ChoiceNumber == nil ||
			*c.ChoiceNumber != 1 || c.ChoiceText == nil || *c.ChoiceText != "選択肢1" {
			t.Errorf("選択肢 = %+v", c)
		}
		if h.ID != f.hint || h.QuestionID != f.question || h.StepNumber == nil ||
			*h.StepNumber != 1 || h.HintText == nil || *h.HintText != "ヒント1" {
			t.Errorf("ヒント = %+v", h)
		}
	})

	t.Run("問題が0件のとき空のスライスを返すこと", func(t *testing.T) {
		got, err := f.svc.FindUnitQuestions(t.Context(), f.second)
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("FindUnitQuestions() = %#v, %v, want 空のスライス", got, err)
		}
	})

	t.Run("削除済みの問題と、有効な問題の削除済みの選択肢・ヒントが含まれないこと", func(t *testing.T) {
		got := f.questions(t)
		if _, ok := got[f.deleted]; ok || len(got) != 2 {
			t.Fatalf("問題 = %+v, want 削除されていない2件", got)
		}
		q := got[f.question]
		if len(q.Choices) != 1 || q.Choices[0].ID != f.choice ||
			len(q.Hints) != 1 || q.Hints[0].ID != f.hint {
			t.Errorf("子の行 = %+v, %+v", q.Choices, q.Hints)
		}
	})
}

func TestFindChoiceNumbers(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("削除済みも含めて番号を返す", func(t *testing.T) {
		got, err := f.svc.FindChoiceNumbers(t.Context(), []uint{f.choice, f.deletedChoice})
		if err != nil || len(got) != 2 || got[f.choice] == nil || *got[f.choice] != 1 ||
			got[f.deletedChoice] == nil || *got[f.deletedChoice] != 2 {
			t.Errorf("FindChoiceNumbers() = %v, %v", got, err)
		}
	})

	t.Run("空なら空のマップ", func(t *testing.T) {
		got, err := f.svc.FindChoiceNumbers(t.Context(), []uint{})
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("FindChoiceNumbers() = %#v, %v, want 空のマップ", got, err)
		}
	})

	t.Run("番号が無ければnil", func(t *testing.T) {
		id := insert(t, f.tx, testdb.QuestionChoices, map[string]any{"question_id": f.question})

		got, err := f.svc.FindChoiceNumbers(t.Context(), []uint{id})
		if number, ok := got[id]; err != nil || !ok || number != nil {
			t.Errorf("FindChoiceNumbers() = %v, %v, want 値がnil", got, err)
		}
	})
}

// answerCase は、解答の確認が失敗する組み合わせです。
type answerCase struct {
	name                   string
	unit, question, choice uint
}

func TestFindQuestionForAnswer(t *testing.T) {
	f := newQuestionFixture(t)

	assertError := func(t *testing.T, want error, cases []answerCase) {
		t.Helper()

		for _, c := range cases {
			_, err := f.svc.FindQuestionForAnswer(t.Context(), c.unit, c.question, c.choice)
			if !errors.Is(err, want) {
				t.Errorf("%s: error = %v, want %v", c.name, err, want)
			}
		}
	}

	t.Run("コースの識別子・選択肢の番号・正解が返ること", func(t *testing.T) {
		got, err := f.svc.FindQuestionForAnswer(t.Context(), f.first, f.question, f.choice)
		want := application.AnswerTargetInfo{
			CourseID: f.course, SelectedChoiceNumber: 1, CorrectAnswer: "2",
		}
		if err != nil || got != want {
			t.Errorf("FindQuestionForAnswer() = %+v, %v, want %+v", got, err, want)
		}
	})

	t.Run("問題が指定の単元に属さない、または削除済みの場合にErrAnswerQuestionNotFoundを返すこと",
		func(t *testing.T) {
			assertError(t, application.ErrAnswerQuestionNotFound, []answerCase{
				{"他の単元", f.second, f.question, f.choice},
				{"削除済みの問題", f.first, f.deleted, f.deletedQuestionChoice},
			})
		})

	t.Run("選択肢が指定の問題のものでない、または削除済みの場合にErrAnswerChoiceNotFoundを返すこと",
		func(t *testing.T) {
			assertError(t, application.ErrAnswerChoiceNotFound, []answerCase{
				{"他の問題の選択肢", f.first, f.question, f.otherChoice},
				{"削除済みの選択肢", f.first, f.question, f.deletedChoice},
				// 選択肢を先に確かめる
				{"単元も選択肢も不一致", f.second, f.question, f.otherChoice},
			})
		})
}

func TestFindQuestionForAnswerUpdate(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("削除済みの問題でも値を返すこと", func(t *testing.T) {
		got, err := f.svc.FindQuestionForAnswerUpdate(
			t.Context(), f.deleted, f.deletedQuestionChoice)
		want := application.AnswerUpdateTargetInfo{SelectedChoiceNumber: 4, CorrectAnswer: "1"}
		if err != nil || got != want {
			t.Errorf("FindQuestionForAnswerUpdate() = %+v, %v, want %+v", got, err, want)
		}
	})

	t.Run("削除済みの選択肢・他の問題の選択肢でErrAnswerChoiceNotFoundを返すこと", func(t *testing.T) {
		for _, choice := range []uint{f.deletedChoice, f.otherChoice} {
			_, err := f.svc.FindQuestionForAnswerUpdate(t.Context(), f.question, choice)
			if !errors.Is(err, application.ErrAnswerChoiceNotFound) {
				t.Errorf("選択肢%d: error = %v", choice, err)
			}
		}
	})
}

func TestQuestionDirectoryError(t *testing.T) {
	db, want := mustClosedDB(t)
	svc := application.NewService(db)

	_, listErr := svc.FindUnitQuestions(t.Context(), 1)
	_, answerErr := svc.FindQuestionForAnswer(t.Context(), 1, 1, 1)
	_, updateErr := svc.FindQuestionForAnswerUpdate(t.Context(), 1, 1)
	_, numberErr := svc.FindChoiceNumbers(t.Context(), []uint{1})

	for _, err := range []error{listErr, answerErr, updateErr, numberErr} {
		if !errors.Is(err, want) || errors.Is(err, application.ErrAnswerChoiceNotFound) {
			t.Errorf("error = %v, want %v", err, want)
		}
	}
}
