package infrastructure_test

import (
	"context"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func questionSearchCalls(s searchSeed) []searchCall {
	return append(questionLookupCalls(s), questionAggregateCalls(s)...)
}

func questionLookupCalls(s searchSeed) []searchCall {
	return []searchCall{
		{"FindQuestionsByUnitID", func(ctx context.Context, db *gorm.DB) (int, error) {
			rows, err := infrastructure.FindQuestionsByUnitID(ctx, db, s.unit)

			return len(rows), err
		}},
		{"FindQuestionChoice", func(ctx context.Context, db *gorm.DB) (int, error) {
			_, found, err := infrastructure.FindQuestionChoice(ctx, db, s.question, s.choice)

			return boolCount(found), err
		}},
		{"FindQuestionChoicesByIDs", func(ctx context.Context, db *gorm.DB) (int, error) {
			numbers, err := infrastructure.FindQuestionChoicesByIDs(ctx, db, []uint{s.choice})

			return len(numbers), err
		}},
		{"FindQuestionInUnit", func(ctx context.Context, db *gorm.DB) (int, error) {
			_, found, err := infrastructure.FindQuestionInUnit(ctx, db, s.unit, s.question)

			return boolCount(found), err
		}},
		{"FindQuestionIncludingDeleted", func(ctx context.Context, db *gorm.DB) (int, error) {
			_, found, err := infrastructure.FindQuestionIncludingDeleted(ctx, db, s.question)

			return boolCount(found), err
		}},
		{"FindQuestionLocations", func(ctx context.Context, db *gorm.DB) (int, error) {
			rows, err := infrastructure.FindQuestionLocations(ctx, db, []uint{s.question})

			return len(rows), err
		}},
	}
}

// questionFixture は、有効な単元・削除済みの単元・削除済みのコースの単元に問題を持つデータです。
type questionFixture struct {
	unitFixture
	q1, q2, deleted       uint // first の単元の問題
	other                 uint // second の単元の問題
	inDeletedUnit         uint
	inDeletedCourse       uint
	choice, deletedChoice uint // q1 の選択肢
	otherChoice           uint // q2 の選択肢
	hint                  uint // q1 のヒント
}

func newQuestionFixture(t *testing.T) questionFixture {
	t.Helper()

	f := questionFixture{unitFixture: newUnitFixture(t)}
	f.q1 = insertQuestion(t, f.tx, f.first, map[string]any{
		"question_text": "問1", "correct_answer": "2",
	})
	f.q2 = insertQuestion(t, f.tx, f.first)
	f.deleted = insertQuestion(t, f.tx, f.first, deletedNow())
	f.other = insertQuestion(t, f.tx, f.second)
	f.inDeletedUnit = insertQuestion(t, f.tx, f.deletedUnit)
	f.inDeletedCourse = insertQuestion(t, f.tx, f.orphanUnit)
	f.choice = insertChoice(t, f.tx, f.q1, 1)
	f.deletedChoice = insertChoice(t, f.tx, f.q1, 2, deletedNow())
	f.otherChoice = insertChoice(t, f.tx, f.q2, 1)
	f.hint = insertHint(t, f.tx, f.q1, 1)
	insertHint(t, f.tx, f.q1, 2, deletedNow())

	return f
}

func TestFindQuestionsByUnitID(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("選択肢・ヒントが一括取得されること、削除済みの問題・選択肢・ヒントが返らないこと",
		func(t *testing.T) {
			counted, queries := countQueries(f.tx)
			got, err := infrastructure.FindQuestionsByUnitID(t.Context(), counted, f.first)
			if err != nil {
				t.Fatalf("FindQuestionsByUnitID() error = %v", err)
			}

			byID := map[uint]infrastructure.QuestionRow{}
			for _, q := range got {
				byID[q.ID] = q
			}
			if len(got) != 2 || byID[f.q2].ID != f.q2 {
				t.Fatalf("問題 = %+v, want 削除されていない2件", got)
			}
			q1 := byID[f.q1]
			if q1.UnitID != f.first || q1.QuestionText != "問1" || q1.CorrectAnswer != "2" ||
				len(q1.Choices) != 1 || q1.Choices[0].ID != f.choice ||
				len(q1.Hints) != 1 || q1.Hints[0].ID != f.hint {
				t.Errorf("問1 = %+v", q1)
			}
			// 問題・選択肢・ヒントの3回
			if n := queries.Load(); n != 3 {
				t.Errorf("クエリの回数 = %d, want 3", n)
			}
		})
}

func TestFindQuestionInUnit(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("コースの識別子が取得できること、他の単元の問題・削除済みの問題で該当なしが返ること",
		func(t *testing.T) {
			got, found, err := infrastructure.FindQuestionInUnit(t.Context(), f.tx, f.first, f.q1)
			if err != nil || !found || got.CourseID != f.course || got.CorrectAnswer != "2" {
				t.Errorf("FindQuestionInUnit() = %+v, %v, %v", got, found, err)
			}

			for _, id := range []uint{f.other, f.deleted} {
				got, found, err := infrastructure.FindQuestionInUnit(t.Context(), f.tx, f.first, id)
				if err != nil || found || got != nil {
					t.Errorf("問題%d = %+v, %v, %v, want 該当なし", id, got, found, err)
				}
			}
		})
}

func TestFindQuestionChoice(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("他の問題の選択肢・削除済みの選択肢で該当なしが返ること", func(t *testing.T) {
		got, found, err := infrastructure.FindQuestionChoice(t.Context(), f.tx, f.q1, f.choice)
		if err != nil || !found || got.ID != f.choice || got.ChoiceNumber == nil ||
			*got.ChoiceNumber != 1 {
			t.Errorf("FindQuestionChoice() = %+v, %v, %v", got, found, err)
		}

		for _, id := range []uint{f.otherChoice, f.deletedChoice} {
			got, found, err := infrastructure.FindQuestionChoice(t.Context(), f.tx, f.q1, id)
			if err != nil || found || got != nil {
				t.Errorf("選択肢%d = %+v, %v, %v, want 該当なし", id, got, found, err)
			}
		}
	})
}

func TestFindQuestionChoicesByIDs(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("削除済みも返す", func(t *testing.T) {
		got, err := infrastructure.FindQuestionChoicesByIDs(
			t.Context(), f.tx, []uint{f.choice, f.deletedChoice, f.otherChoice + 1000})
		if err != nil || len(got) != 2 {
			t.Fatalf("FindQuestionChoicesByIDs() = %v, %v, want 2件", got, err)
		}
		for id, want := range map[uint]int{f.choice: 1, f.deletedChoice: 2} {
			if got[id] == nil || *got[id] != want {
				t.Errorf("選択肢%dの番号 = %v, want %d", id, got[id], want)
			}
		}
	})

	t.Run("番号が無ければnil", func(t *testing.T) {
		id := insert(t, f.tx, testdb.QuestionChoices, map[string]any{"question_id": f.q1})

		got, err := infrastructure.FindQuestionChoicesByIDs(t.Context(), f.tx, []uint{id})
		if number, ok := got[id]; err != nil || !ok || number != nil {
			t.Errorf("FindQuestionChoicesByIDs() = %v, %v, want 値がnil", got, err)
		}
	})

	t.Run("空なら問い合わせない", func(t *testing.T) {
		counted, queries := countQueries(f.tx)

		got, err := infrastructure.FindQuestionChoicesByIDs(t.Context(), counted, nil)
		if err != nil || got == nil || len(got) != 0 || queries.Load() != 0 {
			t.Errorf("FindQuestionChoicesByIDs() = %#v, %v, クエリ %d回", got, err, queries.Load())
		}
	})
}

func TestFindQuestionIncludingDeleted(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("削除済みの問題も返ること", func(t *testing.T) {
		got, found, err := infrastructure.FindQuestionIncludingDeleted(t.Context(), f.tx, f.deleted)
		if err != nil || !found || got.ID != f.deleted || got.DeletedAt == nil {
			t.Errorf("FindQuestionIncludingDeleted() = %+v, %v, %v", got, found, err)
		}

		got, found, err = infrastructure.FindQuestionIncludingDeleted(
			t.Context(), f.tx, f.inDeletedCourse+1000)
		if err != nil || found || got != nil {
			t.Errorf("存在しない問題 = %+v, %v, %v, want 該当なし", got, found, err)
		}
	})
}

func TestFindQuestionLocations(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("問題と単元・コースの対応を返し、削除済みと無い識別子は除くこと", func(t *testing.T) {
		got, err := infrastructure.FindQuestionLocations(t.Context(), f.tx, []uint{
			f.q1, f.deleted, f.inDeletedUnit, f.inDeletedCourse, f.inDeletedCourse + 1000,
		})
		if err != nil || len(got) != 1 {
			t.Fatalf("FindQuestionLocations() = %+v, %v, want 1件", got, err)
		}
		row := got[0]
		if row.QuestionID != f.q1 || row.QuestionText != "問1" || row.UnitID != f.first ||
			row.UnitName == "" || row.CourseID != f.course {
			t.Errorf("row = %+v", row)
		}
	})
}
