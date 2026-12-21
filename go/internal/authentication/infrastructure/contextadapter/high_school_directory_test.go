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

// fakeHighSchoolFinder は、master-data へ渡された引数を記録し、決めた結果を返す偽物です。
type fakeHighSchoolFinder struct {
	refs   []masterdata.HighSchoolRef
	err    error
	gotIDs []uint
	calls  int
}

func (f *fakeHighSchoolFinder) FindHighSchools(
	_ context.Context, ids []uint,
) ([]masterdata.HighSchoolRef, error) {
	f.calls++
	f.gotIDs = ids

	return f.refs, f.err
}

func ptr[T any](v T) *T { return &v }

func TestHighSchoolDirectory_ExistsHighSchool(t *testing.T) {
	ctx := context.Background()

	t.Run("存在する高校でtrue", func(t *testing.T) {
		finder := &fakeHighSchoolFinder{refs: []masterdata.HighSchoolRef{{ID: 3}}}

		got, err := contextadapter.NewHighSchoolDirectory(finder).ExistsHighSchool(ctx, 3)
		if err != nil || !got {
			t.Errorf("ExistsHighSchool() = (%v, %v), want (true, nil)", got, err)
		}
	})

	t.Run("存在しない高校でfalse", func(t *testing.T) {
		finder := &fakeHighSchoolFinder{}

		got, err := contextadapter.NewHighSchoolDirectory(finder).ExistsHighSchool(ctx, 3)
		if err != nil || got {
			t.Errorf("ExistsHighSchool() = (%v, %v), want (false, nil)", got, err)
		}
	})

	t.Run("idが1件の集合として渡される", func(t *testing.T) {
		finder := &fakeHighSchoolFinder{}

		if _, err := contextadapter.NewHighSchoolDirectory(finder).ExistsHighSchool(ctx, 3); err != nil {
			t.Fatalf("ExistsHighSchool() error = %v", err)
		}

		if finder.calls != 1 || !reflect.DeepEqual(finder.gotIDs, []uint{3}) {
			t.Errorf("FindHighSchools ids = %v（%d回）, want [3]（1回）", finder.gotIDs, finder.calls)
		}
	})

	t.Run("master-dataのエラーが伝播する", func(t *testing.T) {
		cause := errors.New("db down")
		finder := &fakeHighSchoolFinder{err: cause}

		_, err := contextadapter.NewHighSchoolDirectory(finder).ExistsHighSchool(ctx, 3)
		if !errors.Is(err, cause) {
			t.Errorf("ExistsHighSchool() error = %v, want %v を含む", err, cause)
		}
	})
}

func TestHighSchoolDirectory_FindHighSchoolByID(t *testing.T) {
	ctx := context.Background()

	t.Run("HighSchoolSummaryへ変換される", func(t *testing.T) {
		finder := &fakeHighSchoolFinder{refs: []masterdata.HighSchoolRef{{
			ID: 3, Name: "第一高校", PrefectureID: 13, SchoolCode: ptr("ABC"), CSVManaged: true,
		}}}

		got, found, err := contextadapter.NewHighSchoolDirectory(finder).FindHighSchoolByID(ctx, 3)
		if err != nil || !found {
			t.Fatalf("FindHighSchoolByID() = (_, %v, %v), want (_, true, nil)", found, err)
		}

		want := application.HighSchoolSummary{ID: 3, Name: "第一高校", SchoolCode: "ABC", CSVManaged: true}
		if got != want {
			t.Errorf("FindHighSchoolByID() = %+v, want %+v", got, want)
		}

		if !reflect.DeepEqual(finder.gotIDs, []uint{3}) {
			t.Errorf("FindHighSchools ids = %v, want [3]", finder.gotIDs)
		}
	})

	t.Run("SchoolCodeがnilなら空文字", func(t *testing.T) {
		finder := &fakeHighSchoolFinder{refs: []masterdata.HighSchoolRef{{ID: 3, Name: "第一高校"}}}

		got, found, err := contextadapter.NewHighSchoolDirectory(finder).FindHighSchoolByID(ctx, 3)
		if err != nil || !found {
			t.Fatalf("FindHighSchoolByID() = (_, %v, %v), want (_, true, nil)", found, err)
		}

		if got.SchoolCode != "" {
			t.Errorf("SchoolCode = %q, want 空文字", got.SchoolCode)
		}
	})

	t.Run("該当なしでfound=false", func(t *testing.T) {
		finder := &fakeHighSchoolFinder{}

		got, found, err := contextadapter.NewHighSchoolDirectory(finder).FindHighSchoolByID(ctx, 3)
		if err != nil || found || got != (application.HighSchoolSummary{}) {
			t.Errorf("FindHighSchoolByID() = (%+v, %v, %v), want (零値, false, nil)", got, found, err)
		}
	})

	t.Run("master-dataのエラーが伝播する", func(t *testing.T) {
		cause := errors.New("db down")
		finder := &fakeHighSchoolFinder{err: cause}

		_, _, err := contextadapter.NewHighSchoolDirectory(finder).FindHighSchoolByID(ctx, 3)
		if !errors.Is(err, cause) {
			t.Errorf("FindHighSchoolByID() error = %v, want %v を含む", err, cause)
		}
	})
}
