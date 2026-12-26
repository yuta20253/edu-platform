package infrastructure_test

import (
	"context"
	"maps"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

func questionAggregateCalls(s searchSeed) []searchCall {
	return []searchCall{
		{"CountActiveQuestions", func(ctx context.Context, db *gorm.DB) (int, error) {
			n, err := infrastructure.CountActiveQuestions(ctx, db)

			return int(n), err
		}},
		{"CountQuestionsByUnitIDs", func(ctx context.Context, db *gorm.DB) (int, error) {
			n, err := infrastructure.CountQuestionsByUnitIDs(ctx, db, []uint{s.unit})

			return int(n), err
		}},
		{"CountQuestionsGroupedByCourseID", func(ctx context.Context, db *gorm.DB) (int, error) {
			counts, err := infrastructure.CountQuestionsGroupedByCourseID(ctx, db, []uint{s.course})

			return len(counts), err
		}},
		{"CountQuestionsGroupedByUnitID", func(ctx context.Context, db *gorm.DB) (int, error) {
			counts, err := infrastructure.CountQuestionsGroupedByUnitID(ctx, db, []uint{s.unit})

			return len(counts), err
		}},
	}
}

func TestCountQuestionsByUnitIDs(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("件数が返ること、削除済みの問題を数えないこと", func(t *testing.T) {
		got, err := infrastructure.CountQuestionsByUnitIDs(t.Context(), f.tx,
			[]uint{f.first, f.second})
		if err != nil || got != 3 {
			t.Errorf("CountQuestionsByUnitIDs() = %d, %v, want 3", got, err)
		}

		got, err = infrastructure.CountQuestionsByUnitIDs(t.Context(), f.tx, []uint{})
		if err != nil || got != 0 {
			t.Errorf("CountQuestionsByUnitIDs(空) = %d, %v, want 0", got, err)
		}
	})
}

func TestCountActiveQuestions(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("削除済みを除いた総数が返ること", func(t *testing.T) {
		// 単元・コースの削除は見ないため、削除済みの単元・コースの問題も数える
		got, err := infrastructure.CountActiveQuestions(t.Context(), f.tx)
		if err != nil || got != 5 {
			t.Errorf("CountActiveQuestions() = %d, %v, want 5", got, err)
		}
	})
}

func TestCountQuestionsGroupedByCourseID(t *testing.T) {
	f := newQuestionFixture(t)
	empty := insertCourse(t, f.tx, f.subject)

	t.Run("コースごとの問題数が正しく集計されること、論理削除済みの単元・問題を除外すること",
		func(t *testing.T) {
			got, err := infrastructure.CountQuestionsGroupedByCourseID(t.Context(), f.tx,
				[]uint{f.course, f.deletedCourse, empty})
			want := map[uint]int64{f.course: 3, f.deletedCourse: 1}
			if err != nil || !maps.Equal(got, want) {
				t.Errorf("CountQuestionsGroupedByCourseID() = %v, %v, want %v", got, err, want)
			}
		})
}

func TestCountQuestionsGroupedByUnitID(t *testing.T) {
	f := newQuestionFixture(t)
	empty := insertUnit(t, f.tx, f.course)

	t.Run("単元ごとの問題数が正しく集計されること、論理削除済みの問題を除外すること",
		func(t *testing.T) {
			got, err := infrastructure.CountQuestionsGroupedByUnitID(t.Context(), f.tx,
				[]uint{f.first, f.second, empty})
			want := map[uint]int64{f.first: 2, f.second: 1}
			if err != nil || !maps.Equal(got, want) {
				t.Errorf("CountQuestionsGroupedByUnitID() = %v, %v, want %v", got, err, want)
			}
		})
}
