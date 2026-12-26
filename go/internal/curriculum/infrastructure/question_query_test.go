package infrastructure_test

import (
	"context"
	"maps"
	"slices"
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
		{"FindCourseSubjects", func(ctx context.Context, db *gorm.DB) (int, error) {
			rows, err := infrastructure.FindCourseSubjects(ctx, db, []uint{s.course})

			return len(rows), err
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

func TestFindCourseSubjects(t *testing.T) {
	f := newUnitFixture(t)

	t.Run("指定したコースの教科の識別子と教科名が返ること／論理削除済みのコースも返ること／"+
		"存在しない識別子が結果に含まれないこと／空のスライスで問い合わせないこと", func(t *testing.T) {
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

func TestFindQuestionLocations(t *testing.T) {
	f := newQuestionFixture(t)

	t.Run("設問テキスト・所属単元・所属コースの対応が返ること、論理削除された設問・単元・コースを"+
		"除外すること、存在しない識別子が結果に含まれないこと", func(t *testing.T) {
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

// 科目の無いコースは、教科が無いため結果に含めません。
func TestFindCourseSubjectsWithoutSubject(t *testing.T) {
	tx := setupTx(t)
	course := insert(t, tx, testdb.Courses, map[string]any{"level_name": "科目なし"})

	got, err := infrastructure.FindCourseSubjects(t.Context(), tx, []uint{course})
	if err != nil || len(got) != 0 {
		t.Errorf("FindCourseSubjects() = %+v, %v, want 0件", got, err)
	}
}
