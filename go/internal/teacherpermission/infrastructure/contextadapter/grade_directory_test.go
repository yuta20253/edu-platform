package contextadapter_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/infrastructure/contextadapter"
)

// fakeGradeFinder は、master-data へ渡された引数を記録し、決めた結果を返す偽物です。
type fakeGradeFinder struct {
	grades []masterdata.GradeRef
	err    error

	gotIDs []uint
}

func (f *fakeGradeFinder) FindGrades(_ context.Context, ids []uint) ([]masterdata.GradeRef, error) {
	f.gotIDs = ids

	return f.grades, f.err
}

func TestFindGradeByID(t *testing.T) {
	ctx := context.Background()

	t.Run("学年を返す", func(t *testing.T) {
		finder := &fakeGradeFinder{grades: []masterdata.GradeRef{
			{ID: 20, HighSchoolID: 3, Year: 2, DisplayName: "2年"},
		}}

		got, found, err := contextadapter.NewGradeDirectory(finder).FindGradeByID(ctx, 20)
		if err != nil || !found {
			t.Fatalf("FindGradeByID() = %+v, %v, %v, want found", got, found, err)
		}

		if want := (application.GradeSummary{ID: 20, Year: 2, DisplayName: "2年"}); got != want {
			t.Errorf("FindGradeByID() = %+v, want %+v", got, want)
		}
		if !reflect.DeepEqual(finder.gotIDs, []uint{20}) {
			t.Errorf("FindGrades の引数 = %v, want [20]", finder.gotIDs)
		}
	})

	t.Run("無ければfoundがfalse", func(t *testing.T) {
		got, found, err := contextadapter.NewGradeDirectory(&fakeGradeFinder{}).FindGradeByID(ctx, 20)
		if err != nil || found || got != (application.GradeSummary{}) {
			t.Errorf("FindGradeByID() = %+v, %v, %v, want zero, false, nil", got, found, err)
		}
	})

	t.Run("master-dataのエラーを返す", func(t *testing.T) {
		boom := errors.New("boom")

		_, _, err := contextadapter.NewGradeDirectory(&fakeGradeFinder{err: boom}).FindGradeByID(ctx, 20)
		if !errors.Is(err, boom) {
			t.Errorf("FindGradeByID() error = %v, want boom", err)
		}
	})
}
