package infrastructure_test

import (
	"context"
	"maps"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

func unitAggregateCalls(s searchSeed) []searchCall {
	return []searchCall{
		{"CountUnitsGroupedByCourseID", func(ctx context.Context, db *gorm.DB) (int, error) {
			counts, err := infrastructure.CountUnitsGroupedByCourseID(ctx, db, []uint{s.course})

			return len(counts), err
		}},
		{"FindCourseAndUnitIDsBySubjectID", func(ctx context.Context, db *gorm.DB) (int, error) {
			_, units, err := infrastructure.FindCourseAndUnitIDsBySubjectID(ctx, db, s.subject)

			return len(units), err
		}},
		{"CountActiveUnits", func(ctx context.Context, db *gorm.DB) (int, error) {
			n, err := infrastructure.CountActiveUnits(ctx, db)

			return int(n), err
		}},
		{"FindUnitIDsWithQuestions", func(ctx context.Context, db *gorm.DB) (int, error) {
			ids, err := infrastructure.FindUnitIDsWithQuestions(ctx, db)

			return len(ids), err
		}},
	}
}

func TestCountUnitsGroupedByCourseID(t *testing.T) {
	f := newUnitFixture(t)
	empty := insertCourse(t, f.tx, f.subject)

	t.Run("有効な単元数をコースごとに集計し、単元が無いコースは含まないこと", func(t *testing.T) {
		got, err := infrastructure.CountUnitsGroupedByCourseID(t.Context(), f.tx,
			[]uint{f.course, f.deletedCourse, empty})
		want := map[uint]int64{f.course: 2, f.deletedCourse: 1}
		if err != nil || !maps.Equal(got, want) {
			t.Errorf("CountUnitsGroupedByCourseID() = %v, %v, want %v", got, err, want)
		}
	})
}

func TestFindCourseAndUnitIDsBySubjectID(t *testing.T) {
	f := newUnitFixture(t)

	t.Run("教科の有効なコースと単元の識別子を返し、該当なしは空であること", func(t *testing.T) {
		courses, units, err := infrastructure.FindCourseAndUnitIDsBySubjectID(
			t.Context(), f.tx, f.subject)
		slices.Sort(units)
		if err != nil || !slices.Equal(courses, []uint{f.course}) ||
			!slices.Equal(units, []uint{f.first, f.second}) {
			t.Errorf("courses = %v, units = %v, err = %v", courses, units, err)
		}

		courses, units, err = infrastructure.FindCourseAndUnitIDsBySubjectID(
			t.Context(), f.tx, f.subject+1000)
		if err != nil || courses == nil || units == nil || len(courses)+len(units) != 0 {
			t.Errorf("該当なし: courses = %#v, units = %#v, err = %v", courses, units, err)
		}
	})
}

func TestCountActiveUnits(t *testing.T) {
	f := newUnitFixture(t)

	t.Run("論理削除された単元・コースを除外して件数が集計されること", func(t *testing.T) {
		got, err := infrastructure.CountActiveUnits(t.Context(), f.tx)
		if err != nil || got != 2 {
			t.Errorf("CountActiveUnits() = %d, %v, want 2", got, err)
		}
	})
}

func TestFindUnitIDsWithQuestions(t *testing.T) {
	f := newUnitFixture(t)
	insertQuestion(t, f.tx, f.first)
	insertQuestion(t, f.tx, f.first)
	insertQuestion(t, f.tx, f.second, deletedNow())
	insertQuestion(t, f.tx, f.deletedUnit)
	insertQuestion(t, f.tx, f.orphanUnit)

	t.Run("問題を1件以上持つ単元の識別子が返ること、論理削除された単元・コース・問題を除外すること",
		func(t *testing.T) {
			got, err := infrastructure.FindUnitIDsWithQuestions(t.Context(), f.tx)
			if err != nil || !slices.Equal(got, []uint{f.first}) {
				t.Errorf("FindUnitIDsWithQuestions() = %v, %v, want [%d]", got, err, f.first)
			}
		})
}
