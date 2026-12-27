package application_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestFindQuestionLocations(t *testing.T) {
	f := newUnitFixture(t)
	question := insertQuestion(t, f.tx, f.first, map[string]any{"question_text": "問1"})

	t.Run("設問テキスト・所属単元・所属コースの対応が返ること", func(t *testing.T) {
		got, err := f.svc.FindQuestionLocations(t.Context(), []uint{question})
		want := application.QuestionLocationInfo{
			QuestionID: question, QuestionText: "問1", UnitID: f.first, UnitName: "方程式",
			CourseID: f.course,
		}
		if err != nil || len(got) != 1 || got[0] != want {
			t.Errorf("FindQuestionLocations() = %+v, %v, want %+v", got, err, want)
		}
	})

	t.Run("存在しない識別子を含む場合、存在するものだけが返ること", func(t *testing.T) {
		got, err := f.svc.FindQuestionLocations(t.Context(), []uint{question, question + 1000})
		if err != nil || len(got) != 1 || got[0].QuestionID != question {
			t.Errorf("FindQuestionLocations() = %+v, %v, want 1件", got, err)
		}

		got, err = f.svc.FindQuestionLocations(t.Context(), nil)
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("FindQuestionLocations(nil) = %#v, %v, want 空のスライス", got, err)
		}
	})
}

func TestFindCourseAndUnitIDsBySubject(t *testing.T) {
	tx := setupTx(t)
	svc := application.NewService(tx)
	subject := insertSubject(t, tx, "数学"+testdb.Unique(t))
	empty := insertSubject(t, tx, "英語"+testdb.Unique(t))
	course := insertCourse(t, tx, subject)
	unit := insertUnit(t, tx, course)

	t.Run("指定した教科に属するコース・単元の識別子が返ること", func(t *testing.T) {
		got, err := svc.FindCourseAndUnitIDsBySubject(t.Context(), subject)
		if err != nil || !slices.Equal(got.CourseIDs, []uint{course}) ||
			!slices.Equal(got.UnitIDs, []uint{unit}) {
			t.Errorf("FindCourseAndUnitIDsBySubject() = %+v, %v", got, err)
		}
	})

	t.Run("該当するコースがない場合に空のスライスを返すこと", func(t *testing.T) {
		got, err := svc.FindCourseAndUnitIDsBySubject(t.Context(), empty)
		if err != nil || got.CourseIDs == nil || got.UnitIDs == nil ||
			len(got.CourseIDs)+len(got.UnitIDs) != 0 {
			t.Errorf("FindCourseAndUnitIDsBySubject() = %#v, %v", got, err)
		}
	})
}

func TestFindContentInventory(t *testing.T) {
	f := newUnitFixture(t) // second は削除済みの単元
	third := insertUnit(t, f.tx, f.course)
	insertQuestion(t, f.tx, f.first)
	insertQuestion(t, f.tx, f.first)
	insertQuestion(t, f.tx, third, deletedNow())

	got, err := f.svc.FindContentInventory(t.Context())
	if err != nil {
		t.Fatalf("FindContentInventory() error = %v", err)
	}

	t.Run("有効な単元の総数が返ること", func(t *testing.T) {
		if got.TotalUnits != 2 {
			t.Errorf("TotalUnits = %d, want 2", got.TotalUnits)
		}
	})
	t.Run("問題を1件以上持つ単元の識別子の集合が返ること", func(t *testing.T) {
		if !slices.Equal(got.UnitIDsWithQuestions, []uint{f.first}) {
			t.Errorf("UnitIDsWithQuestions = %v, want [%d]", got.UnitIDsWithQuestions, f.first)
		}
	})
}

func TestAdminAnalyticsError(t *testing.T) {
	db, want := mustClosedDB(t)
	svc := application.NewService(db)

	_, locationErr := svc.FindQuestionLocations(t.Context(), []uint{1})
	_, idsErr := svc.FindCourseAndUnitIDsBySubject(t.Context(), 1)
	_, inventoryErr := svc.FindContentInventory(t.Context())

	for _, err := range []error{locationErr, idsErr, inventoryErr} {
		if !errors.Is(err, want) {
			t.Errorf("error = %v, want %v", err, want)
		}
	}
}
