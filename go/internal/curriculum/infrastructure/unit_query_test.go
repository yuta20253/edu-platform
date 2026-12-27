package infrastructure_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

func unitRowIDs(rows []infrastructure.UnitRow) []uint {
	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}

	return ids
}

func unitSearchCalls(s searchSeed) []searchCall {
	return append(unitLookupCalls(s), unitAggregateCalls(s)...)
}

func unitLookupCalls(s searchSeed) []searchCall {
	return []searchCall{
		{"CountUnitsByIDs", func(ctx context.Context, db *gorm.DB) (int, error) {
			n, err := infrastructure.CountUnitsByIDs(ctx, db, []uint{s.unit})

			return int(n), err
		}},
		{"FindUnitsByIDs", func(ctx context.Context, db *gorm.DB) (int, error) {
			rows, err := infrastructure.FindUnitsByIDs(ctx, db, []uint{s.unit})

			return len(rows), err
		}},
		{"FindUnitByID", func(ctx context.Context, db *gorm.DB) (int, error) {
			row, err := infrastructure.FindUnitByID(ctx, db, s.unit)

			return boolCount(row != nil), err
		}},
		{"FindUnitsByCourseID", func(ctx context.Context, db *gorm.DB) (int, error) {
			rows, err := infrastructure.FindUnitsByCourseID(ctx, db, s.course)

			return len(rows), err
		}},
		{"FindUnitForDetail", func(ctx context.Context, db *gorm.DB) (int, error) {
			_, found, err := infrastructure.FindUnitForDetail(ctx, db, s.course, s.unit)

			return boolCount(found), err
		}},
	}
}

// unitFixture は、有効なコースと削除済みのコースに、有効な単元と削除済みの単元を持つデータです。
type unitFixture struct {
	tx                             *gorm.DB
	subject, course, deletedCourse uint
	first, second, deletedUnit     uint
	orphanUnit                     uint // 削除済みのコースの単元
}

func newUnitFixture(t *testing.T) unitFixture {
	t.Helper()

	tx := setupTx(t)
	f := unitFixture{tx: tx}
	f.subject = insertSubject(t, tx, "数学"+testdb.Unique(t))
	f.course = insertCourse(t, tx, f.subject, map[string]any{
		"level_number": 2, "level_name": "標準",
	})
	f.deletedCourse = insertCourse(t, tx, f.subject, deletedNow())
	f.first = insertUnit(t, tx, f.course)
	f.second = insertUnit(t, tx, f.course)
	f.deletedUnit = insertUnit(t, tx, f.course, deletedNow())
	f.orphanUnit = insertUnit(t, tx, f.deletedCourse)

	return f
}

func TestCountUnitsByIDs(t *testing.T) {
	f := newUnitFixture(t)

	t.Run("件数が返ること、論理削除済みの単元も数えること", func(t *testing.T) {
		got, err := infrastructure.CountUnitsByIDs(t.Context(), f.tx,
			[]uint{f.first, f.deletedUnit, f.orphanUnit, f.orphanUnit + 1000})
		if err != nil || got != 3 {
			t.Errorf("CountUnitsByIDs() = %d, %v, want 3", got, err)
		}

		got, err = infrastructure.CountUnitsByIDs(t.Context(), f.tx, nil)
		if err != nil || got != 0 {
			t.Errorf("CountUnitsByIDs(nil) = %d, %v, want 0", got, err)
		}
	})
}

func TestFindUnitsByIDs(t *testing.T) {
	f := newUnitFixture(t)

	t.Run("コースと結合してレベル番号・レベル名が取得できること", func(t *testing.T) {
		got, err := infrastructure.FindUnitsByIDs(t.Context(), f.tx,
			[]uint{f.first, f.deletedUnit, f.orphanUnit + 1000})
		if err != nil {
			t.Fatalf("FindUnitsByIDs() error = %v", err)
		}

		byID := map[uint]infrastructure.UnitWithCourseRow{}
		for _, r := range got {
			byID[r.ID] = r
		}
		if len(got) != 2 || byID[f.deletedUnit].DeletedAt == nil {
			t.Fatalf("FindUnitsByIDs() = %+v, want 削除済みを含む2件", got)
		}
		row := byID[f.first]
		if row.CourseID != f.course || row.UnitName == "" || row.LevelNumber != 2 ||
			row.LevelName != "標準" {
			t.Errorf("row = %+v", row)
		}
	})
}

func TestFindUnitByID(t *testing.T) {
	f := newUnitFixture(t)

	t.Run("1件取得できること、存在しない識別子で該当なしが返ること", func(t *testing.T) {
		got, err := infrastructure.FindUnitByID(t.Context(), f.tx, f.first)
		if err != nil || got == nil || got.ID != f.first || got.LevelName != "標準" {
			t.Errorf("FindUnitByID() = %+v, %v", got, err)
		}

		got, err = infrastructure.FindUnitByID(t.Context(), f.tx, f.orphanUnit+1000)
		if got != nil || !errors.Is(err, infrastructure.ErrUnitNotFound) ||
			errors.Is(err, gorm.ErrRecordNotFound) {
			t.Errorf("FindUnitByID(存在しない) = %+v, %v, want 該当なし", got, err)
		}
	})
}

func TestFindUnitsByCourseID(t *testing.T) {
	f := newUnitFixture(t)

	t.Run("id昇順で取得されること、論理削除済みの単元を除外すること", func(t *testing.T) {
		got, err := infrastructure.FindUnitsByCourseID(t.Context(), f.tx, f.course)
		if ids, want := unitRowIDs(got), []uint{f.first, f.second}; err != nil ||
			!slices.Equal(ids, want) {
			t.Errorf("FindUnitsByCourseID() ids = %v, %v, want %v", ids, err, want)
		}
	})
}

func TestFindUnitForDetail(t *testing.T) {
	t.Run("指定コースの単元詳細を並び順どおりに返し、削除済みの問題等は除くこと",
		testFindUnitForDetail)
}

// detailFixture は、FindUnitForDetail のテストで取得されるはずのデータの識別子です。
type detailFixture struct {
	unitFixture
	questions, choices, hints, explanations []uint
}

func newDetailFixture(t *testing.T) detailFixture {
	t.Helper()

	f := detailFixture{unitFixture: newUnitFixture(t)}
	first := insertQuestion(t, f.tx, f.first)
	second := insertQuestion(t, f.tx, f.first)
	f.questions = []uint{first, second}
	insertQuestion(t, f.tx, f.first, deletedNow())

	// 並び順が登録順と異なるように登録する
	choice2 := insertChoice(t, f.tx, first, 2)
	choice1 := insertChoice(t, f.tx, first, 1)
	insertChoice(t, f.tx, first, 3, deletedNow())
	f.choices = []uint{choice1, choice2}

	hint2 := insertHint(t, f.tx, first, 2)
	hint1 := insertHint(t, f.tx, first, 1)
	insertHint(t, f.tx, first, 3, deletedNow())
	f.hints = []uint{hint1, hint2}

	f.explanations = []uint{
		insertExplanation(t, f.tx, first, "b"), insertExplanation(t, f.tx, first, "a"),
	}
	insertExplanation(t, f.tx, first, "c", deletedNow())

	return f
}

func testFindUnitForDetail(t *testing.T) {
	f := newDetailFixture(t)

	got, found, err := infrastructure.FindUnitForDetail(t.Context(), f.tx, f.course, f.first)
	if err != nil || !found {
		t.Fatalf("FindUnitForDetail() = %v, %v, want found", found, err)
	}
	assertUnitDetail(t, f, got)

	got, found, err = infrastructure.FindUnitForDetail(t.Context(), f.tx, f.deletedCourse, f.first)
	if err != nil || found || got != nil {
		t.Errorf("別のコースの単元 = %+v, %v, %v, want 該当なし", got, found, err)
	}

	// 単元とコースは削除済みでも返す
	for _, ids := range [][2]uint{{f.course, f.deletedUnit}, {f.deletedCourse, f.orphanUnit}} {
		if _, found, err := infrastructure.FindUnitForDetail(
			t.Context(), f.tx, ids[0], ids[1]); err != nil || !found {
			t.Errorf("FindUnitForDetail(%v) = %v, %v, want found", ids, found, err)
		}
	}
}

func assertUnitDetail(t *testing.T, f detailFixture, got *infrastructure.UnitDetailRow) {
	t.Helper()

	if got.ID != f.first || got.CourseID != f.course || got.UnitName == "" ||
		got.SubjectID == nil || *got.SubjectID != f.subject || got.SubjectName == nil ||
		got.LevelName != "標準" || got.LevelNumber != 2 {
		t.Errorf("単元・コース = %+v", got)
	}

	var questions, choices, hints, explanations []uint
	for _, q := range got.Questions {
		questions = append(questions, q.ID)
		for _, c := range q.Choices {
			choices = append(choices, c.ID)
		}
		for _, h := range q.Hints {
			hints = append(hints, h.ID)
		}
		for _, e := range q.Explanations {
			explanations = append(explanations, e.ID)
		}
	}
	if !slices.Equal(questions, f.questions) || !slices.Equal(choices, f.choices) ||
		!slices.Equal(hints, f.hints) || !slices.Equal(explanations, f.explanations) {
		t.Errorf("問題 = %v, 選択肢 = %v, ヒント = %v, 解説 = %v, want %v, %v, %v, %v",
			questions, choices, hints, explanations,
			f.questions, f.choices, f.hints, f.explanations)
	}
}
