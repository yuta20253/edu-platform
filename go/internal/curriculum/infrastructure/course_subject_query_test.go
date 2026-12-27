package infrastructure_test

import (
	"context"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func courseSubjectSearchCalls(s searchSeed) []searchCall {
	return []searchCall{
		{"FindCourseSubjects", func(ctx context.Context, db *gorm.DB) (int, error) {
			rows, err := infrastructure.FindCourseSubjects(ctx, db, []uint{s.course})

			return len(rows), err
		}},
	}
}

func TestFindCourseSubjects(t *testing.T) {
	f := newUnitFixture(t)

	t.Run("指定コースの教科を削除済みも返し、無い識別子と空入力は除くこと", func(t *testing.T) {
		got, err := infrastructure.FindCourseSubjects(t.Context(), f.tx,
			[]uint{f.course, f.deletedCourse, f.deletedCourse + 1000})
		if err != nil {
			t.Fatalf("FindCourseSubjects() error = %v", err)
		}
		var ids []uint
		for _, r := range got {
			ids = append(ids, r.CourseID)
			if r.SubjectID != f.subject || r.SubjectName == "" {
				t.Errorf("row = %+v", r)
			}
		}
		slices.Sort(ids)
		if !slices.Equal(ids, []uint{f.course, f.deletedCourse}) {
			t.Errorf("ids = %v", ids)
		}

		counted, queries := countQueries(f.tx)
		got, err = infrastructure.FindCourseSubjects(t.Context(), counted, []uint{})
		if err != nil || len(got) != 0 || queries.Load() != 0 {
			t.Errorf("空: %+v, %v, クエリ%d回, want 0件・0回", got, err, queries.Load())
		}
	})
}

// 科目の無いコースは、教科が無いため結果に含めません。
func TestFindCourseSubjectsWithoutSubject(t *testing.T) {
	tx := setupTx(t)
	course := insert(t, tx, testdb.Courses, map[string]any{"level_name": "科目なし"})

	got, err := infrastructure.FindCourseSubjects(t.Context(), tx, []uint{course})
	if err != nil || len(got) != 0 {
		t.Errorf("FindCourseSubjects() = %+v, %v, want 0件", got, err)
	}
}
