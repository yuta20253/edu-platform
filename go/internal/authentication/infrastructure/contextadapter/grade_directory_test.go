package contextadapter_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/masterdata"
)

// fakeGradeFinder は、master-data へ渡された引数を記録し、決めた結果を返す偽物です。
type fakeGradeFinder struct {
	byIDs          []masterdata.GradeRef
	byHighSchoolID []masterdata.GradeRef
	err            error

	gotIDs          []uint
	gotHighSchoolID uint
}

func (f *fakeGradeFinder) FindGrades(_ context.Context, ids []uint) ([]masterdata.GradeRef, error) {
	f.gotIDs = ids

	return f.byIDs, f.err
}

func (f *fakeGradeFinder) FindGradesByHighSchoolID(
	_ context.Context, highSchoolID uint,
) ([]masterdata.GradeRef, error) {
	f.gotHighSchoolID = highSchoolID

	return f.byHighSchoolID, f.err
}

func TestGradeDirectory_ExistsGradeInHighSchool(t *testing.T) {
	ctx := context.Background()
	grades := []masterdata.GradeRef{
		{ID: 20, HighSchoolID: 3, Year: 1}, {ID: 21, HighSchoolID: 3, Year: 2},
	}

	t.Run("高校に属する学年でtrue", func(t *testing.T) {
		finder := &fakeGradeFinder{byHighSchoolID: grades}

		got, err := contextadapter.NewGradeDirectory(finder).ExistsGradeInHighSchool(ctx, 3, 21)
		if err != nil || !got {
			t.Errorf("ExistsGradeInHighSchool() = (%v, %v), want (true, nil)", got, err)
		}
	})

	t.Run("高校のidが渡され属さない学年でfalse", func(t *testing.T) {
		finder := &fakeGradeFinder{byHighSchoolID: grades}

		got, err := contextadapter.NewGradeDirectory(finder).ExistsGradeInHighSchool(ctx, 3, 99)
		if err != nil || got {
			t.Errorf("ExistsGradeInHighSchool() = (%v, %v), want (false, nil)", got, err)
		}

		if finder.gotHighSchoolID != 3 {
			t.Errorf("FindGradesByHighSchoolID の高校のid = %d, want 3", finder.gotHighSchoolID)
		}
	})

	t.Run("高校に学年が無ければfalse", func(t *testing.T) {
		finder := &fakeGradeFinder{}

		got, err := contextadapter.NewGradeDirectory(finder).ExistsGradeInHighSchool(ctx, 3, 20)
		if err != nil || got {
			t.Errorf("ExistsGradeInHighSchool() = (%v, %v), want (false, nil)", got, err)
		}
	})

	t.Run("master-dataのエラーが伝播する", func(t *testing.T) {
		cause := errors.New("db down")
		finder := &fakeGradeFinder{err: cause}

		_, err := contextadapter.NewGradeDirectory(finder).ExistsGradeInHighSchool(ctx, 3, 20)
		if !errors.Is(err, cause) {
			t.Errorf("ExistsGradeInHighSchool() error = %v, want %v を含む", err, cause)
		}
	})
}

func TestGradeDirectory_FindGradeByID(t *testing.T) {
	ctx := context.Background()

	t.Run("GradeSummaryへ変換される", func(t *testing.T) {
		finder := &fakeGradeFinder{byIDs: []masterdata.GradeRef{
			{ID: 20, HighSchoolID: 3, Year: 1, DisplayName: "1年"},
		}}

		got, found, err := contextadapter.NewGradeDirectory(finder).FindGradeByID(ctx, 20)
		if err != nil || !found {
			t.Fatalf("FindGradeByID() = (_, %v, %v), want (_, true, nil)", found, err)
		}

		want := application.GradeSummary{ID: 20, Year: 1, DisplayName: "1年"}
		if got != want {
			t.Errorf("FindGradeByID() = %+v, want %+v", got, want)
		}

		if !reflect.DeepEqual(finder.gotIDs, []uint{20}) {
			t.Errorf("FindGrades ids = %v, want [20]", finder.gotIDs)
		}
	})

	t.Run("該当なしでfound=false", func(t *testing.T) {
		finder := &fakeGradeFinder{}

		got, found, err := contextadapter.NewGradeDirectory(finder).FindGradeByID(ctx, 20)
		if err != nil || found || got != (application.GradeSummary{}) {
			t.Errorf("FindGradeByID() = (%+v, %v, %v), want (零値, false, nil)", got, found, err)
		}
	})

	t.Run("master-dataのエラーが伝播する", func(t *testing.T) {
		cause := errors.New("db down")
		finder := &fakeGradeFinder{err: cause}

		_, _, err := contextadapter.NewGradeDirectory(finder).FindGradeByID(ctx, 20)
		if !errors.Is(err, cause) {
			t.Errorf("FindGradeByID() error = %v, want %v を含む", err, cause)
		}
	})
}
