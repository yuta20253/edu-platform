package application_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
)

func TestFindUnitDetail(t *testing.T) {
	f := newAdminFixture(t)

	t.Run("courseID配下にunitIDが存在する場合に問題一覧（選択肢・ヒント・解説を含む）が返ること",
		func(t *testing.T) { assertFindUnitDetail(t, f) })

	assertNotFound := func(t *testing.T, courseID, unitID uint) {
		t.Helper()

		_, found, err := f.svc.FindUnitDetail(t.Context(), courseID, unitID)
		if err != nil || found {
			t.Errorf("FindUnitDetail() found = %v, %v, want false", found, err)
		}
	}
	t.Run("単元が存在しない場合にfound=falseを返すこと", func(t *testing.T) {
		assertNotFound(t, f.algebra, f.deletedUnit+1000)
	})
	t.Run("別のコースに属する単元IDを指定した場合にfound=falseを返すこと", func(t *testing.T) {
		assertNotFound(t, f.geometry, f.unit)
	})
}

func assertFindUnitDetail(t *testing.T, f adminFixture) {
	t.Helper()

	choice := insertChoice(t, f.tx, f.question, 1)
	hint := insertHint(t, f.tx, f.question, 1)
	explanation := insertExplanation(t, f.tx, f.question, "a")

	got, found, err := f.svc.FindUnitDetail(t.Context(), f.algebra, f.unit)
	want := application.UnitDetail{
		ID: f.unit, CourseID: f.algebra, UnitName: "方程式",
		Course: application.CourseRef{
			ID: f.algebra, SubjectID: f.math, SubjectName: "数学", LevelName: "B代数",
			LevelNumber: 1,
		},
		Questions: []application.QuestionDetail{
			{
				ID: f.question, QuestionText: "問1", CorrectAnswer: "2",
				Choices: []application.ChoiceDetail{
					{ID: choice, ChoiceNumber: 1, Text: "選択肢1"},
				},
				Hints:        []application.HintDetail{{ID: hint, StepNumber: 1, Text: "ヒント1"}},
				Explanations: []application.ExplanationDetail{{ID: explanation, Text: "解説a"}},
			},
			{
				ID: f.second, QuestionText: "問2", CorrectAnswer: "1",
				Choices:      []application.ChoiceDetail{},
				Hints:        []application.HintDetail{},
				Explanations: []application.ExplanationDetail{},
			},
		},
	}
	if err != nil || !found || !reflect.DeepEqual(got, want) {
		t.Errorf("FindUnitDetail() = %+v, %v, %v, want %+v", got, found, err, want)
	}
}

func TestAdminUnitDetailError(t *testing.T) {
	db, want := mustClosedDB(t)

	_, found, err := application.NewService(db).FindUnitDetail(t.Context(), 1, 1)

	if found || !errors.Is(err, want) {
		t.Errorf("FindUnitDetail() = %v, %v, want %v", found, err, want)
	}
}
