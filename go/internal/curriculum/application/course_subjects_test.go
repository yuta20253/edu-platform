package application_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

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

func TestCourseSubjectsError(t *testing.T) {
	db, want := mustClosedDB(t)

	_, err := application.NewService(db).FindCourseSubjects(t.Context(), []uint{1})

	if !errors.Is(err, want) {
		t.Errorf("FindCourseSubjects() error = %v, want %v", err, want)
	}
}
