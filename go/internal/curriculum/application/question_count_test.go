package application_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func TestCountQuestions(t *testing.T) {
	f := newUnitFixture(t)
	insertQuestion(t, f.tx, f.first)
	insertQuestion(t, f.tx, f.first)
	insertQuestion(t, f.tx, f.second)
	other := insertUnit(t, f.tx, f.course)
	insertQuestion(t, f.tx, other, deletedNow())

	assertCount := func(t *testing.T, ids []uint, want int) {
		t.Helper()

		got, err := f.svc.CountQuestions(t.Context(), ids)
		if err != nil || got != want {
			t.Errorf("CountQuestions(%v) = %d, %v, want %d", ids, got, err, want)
		}
	}

	t.Run("指定された単元に属する問題の件数が返ること", func(t *testing.T) {
		assertCount(t, []uint{f.first}, 2)
		assertCount(t, []uint{f.first, f.second}, 3)
	})
	t.Run("論理削除された問題を数えないこと", func(t *testing.T) {
		assertCount(t, []uint{other}, 0)
	})
	t.Run("空の集合で0を返すこと", func(t *testing.T) {
		assertCount(t, []uint{}, 0)
		assertCount(t, nil, 0)
	})
}

func TestCountAllQuestions(t *testing.T) {
	f := newUnitFixture(t)

	t.Run("削除されていない問題の総数を返すこと", func(t *testing.T) {
		insertQuestion(t, f.tx, f.first)
		insertQuestion(t, f.tx, f.second) // 単元が削除済みでも数える
		insertQuestion(t, f.tx, f.first, deletedNow())

		got, err := f.svc.CountAllQuestions(t.Context())
		if err != nil || got != 2 {
			t.Errorf("CountAllQuestions() = %d, %v, want 2", got, err)
		}
	})
}

func TestFindCourseSubjects(t *testing.T) {
	tx := setupTx(t)
	svc := application.NewService(tx)
	name := "数学" + testdb.Unique(t)
	subject := insertSubject(t, tx, name)
	course := insertCourse(t, tx, subject, deletedNow())

	t.Run("教科の識別子と教科名を返す", func(t *testing.T) {
		got, err := svc.FindCourseSubjects(t.Context(), []uint{course, course + 1000})
		want := application.CourseSubjectInfo{
			CourseID: course, SubjectID: subject, SubjectName: name,
		}
		if err != nil || len(got) != 1 || got[0] != want {
			t.Errorf("FindCourseSubjects() = %+v, %v, want %+v", got, err, want)
		}

		got, err = svc.FindCourseSubjects(t.Context(), nil)
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("FindCourseSubjects(nil) = %#v, %v, want 空のスライス", got, err)
		}
	})
}

func TestQuestionCountError(t *testing.T) {
	db, want := mustClosedDB(t)
	svc := application.NewService(db)

	_, countErr := svc.CountQuestions(t.Context(), []uint{1})
	_, allErr := svc.CountAllQuestions(t.Context())
	_, subjectErr := svc.FindCourseSubjects(t.Context(), []uint{1})

	for _, err := range []error{countErr, allErr, subjectErr} {
		if !errors.Is(err, want) {
			t.Errorf("error = %v, want %v", err, want)
		}
	}
}
