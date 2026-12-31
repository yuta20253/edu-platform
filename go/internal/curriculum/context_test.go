package curriculum_test

import (
	"errors"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// fixture は、コース・単元・問題・選択肢を1件ずつ持つデータと、その Context です。
type fixture struct {
	ctx                                     *curriculum.Context
	tx                                      *gorm.DB
	subject, course, unit, question, choice uint
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Subjects, testdb.Courses, testdb.Units, testdb.Questions,
		testdb.QuestionChoices, testdb.QuestionHints, testdb.QuestionExplanations)
	tx := testdb.Begin(t, db)

	f := fixture{ctx: curriculum.NewContext(tx, nil), tx: tx}
	f.subject = testdb.Insert(t, tx, testdb.Subjects, map[string]any{"name": "数学"})
	f.course = testdb.Insert(t, tx, testdb.Courses, map[string]any{
		"subject_id": f.subject, "level_name": "標準",
	})
	f.unit = testdb.Insert(t, tx, testdb.Units, map[string]any{
		"course_id": f.course, "unit_name": "方程式",
	})
	f.question = testdb.Insert(t, tx, testdb.Questions, map[string]any{
		"unit_id": f.unit, "question_text": "問1", "correct_answer": "1",
	})
	f.choice = testdb.Insert(t, tx, testdb.QuestionChoices, map[string]any{
		"question_id": f.question, "choice_number": 1,
	})

	return f
}

func TestContextPublicOperations(t *testing.T) {
	t.Run("Contextのメソッドから単元の存在確認が正しい結果を返すこと", testUnitOperations)
	t.Run("Contextのメソッドから問題の一覧・解答対象の確認・問題数の集計が正しい結果を返すこと",
		testQuestionOperations)
	t.Run("Contextから管理者向けのコース検索・詳細・単元詳細が正しく返ること", testAdminCourseOperations)
	t.Run("Contextから問題の所属・教科の識別子・単元の在庫が正しく返ること", testAdminAnalyticsOperations)
	t.Run("エラーをルートから判定できる", testPublicErrors)
}

func TestContext_FindChoiceNumbers(t *testing.T) {
	f := newFixture(t)

	t.Run("番号を返す", func(t *testing.T) {
		got, err := f.ctx.FindChoiceNumbers(t.Context(), []uint{f.choice})
		if err != nil || len(got) != 1 || got[f.choice] == nil || *got[f.choice] != 1 {
			t.Errorf("FindChoiceNumbers() = %v, %v", got, err)
		}
	})
}

func testUnitOperations(t *testing.T) {
	f := newFixture(t)

	exists, err := f.ctx.ExistsAllUnits(t.Context(), []uint{f.unit})
	if err != nil || !exists {
		t.Errorf("ExistsAllUnits() = %v, %v, want true", exists, err)
	}
	exists, err = f.ctx.ExistsAllUnits(t.Context(), []uint{f.unit + 1000})
	if err != nil || exists {
		t.Errorf("ExistsAllUnits(存在しない) = %v, %v, want false", exists, err)
	}

	units, err := f.ctx.FindUnitsByIDs(t.Context(), []uint{f.unit})
	if err != nil || len(units) != 1 || units[0].ID != f.unit || units[0].CourseLevelName != "標準" {
		t.Errorf("FindUnitsByIDs() = %+v, %v", units, err)
	}
}

func testQuestionOperations(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()

	questions, err := f.ctx.FindUnitQuestions(ctx, f.unit)
	if err != nil || len(questions) != 1 || questions[0].ID != f.question ||
		len(questions[0].Choices) != 1 {
		t.Errorf("FindUnitQuestions() = %+v, %v", questions, err)
	}

	target, err := f.ctx.FindQuestionForAnswer(ctx, f.unit, f.question, f.choice)
	wantTarget := curriculum.AnswerTargetInfo{
		CourseID: f.course, SelectedChoiceNumber: 1, CorrectAnswer: "1",
	}
	if err != nil || target != wantTarget {
		t.Errorf("FindQuestionForAnswer() = %+v, %v", target, err)
	}

	update, err := f.ctx.FindQuestionForAnswerUpdate(ctx, f.question, f.choice)
	wantUpdate := curriculum.AnswerUpdateTargetInfo{SelectedChoiceNumber: 1, CorrectAnswer: "1"}
	if err != nil || update != wantUpdate {
		t.Errorf("FindQuestionForAnswerUpdate() = %+v, %v", update, err)
	}

	assertCounts(t, f)
}

func assertCounts(t *testing.T, f fixture) {
	t.Helper()

	count, err := f.ctx.CountQuestions(t.Context(), []uint{f.unit})
	if err != nil || count != 1 {
		t.Errorf("CountQuestions() = %d, %v, want 1", count, err)
	}
	all, err := f.ctx.CountAllQuestions(t.Context())
	if err != nil || all != 1 {
		t.Errorf("CountAllQuestions() = %d, %v, want 1", all, err)
	}

	subjects, err := f.ctx.FindCourseSubjects(t.Context(), []uint{f.course})
	want := []curriculum.CourseSubjectInfo{
		{CourseID: f.course, SubjectID: f.subject, SubjectName: "数学"},
	}
	if err != nil || !slices.Equal(subjects, want) {
		t.Errorf("FindCourseSubjects() = %+v, %v, want %+v", subjects, err, want)
	}
}

func testAdminCourseOperations(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()

	courses, total, err := f.ctx.SearchCourses(ctx, curriculum.SearchCoursesParams{Keyword: "標準"})
	if err != nil || total != 1 || len(courses) != 1 || courses[0].UnitsCount != 1 ||
		courses[0].QuestionsCount != 1 {
		t.Errorf("SearchCourses() = %+v, %d, %v", courses, total, err)
	}

	course, found, err := f.ctx.FindCourseDetail(ctx, f.course)
	if err != nil || !found || len(course.Units) != 1 || course.Units[0].QuestionsCount != 1 {
		t.Errorf("FindCourseDetail() = %+v, %v, %v", course, found, err)
	}

	unit, found, err := f.ctx.FindUnitDetail(ctx, f.course, f.unit)
	if err != nil || !found || unit.Course.SubjectName != "数学" || len(unit.Questions) != 1 ||
		len(unit.Questions[0].Choices) != 1 {
		t.Errorf("FindUnitDetail() = %+v, %v, %v", unit, found, err)
	}
}

func testAdminAnalyticsOperations(t *testing.T) {
	f := newFixture(t)
	ctx := t.Context()

	locations, err := f.ctx.FindQuestionLocations(ctx, []uint{f.question})
	if err != nil || len(locations) != 1 || locations[0].UnitID != f.unit ||
		locations[0].CourseID != f.course {
		t.Errorf("FindQuestionLocations() = %+v, %v", locations, err)
	}

	ids, err := f.ctx.FindCourseAndUnitIDsBySubject(ctx, f.subject)
	if err != nil || !slices.Equal(ids.CourseIDs, []uint{f.course}) ||
		!slices.Equal(ids.UnitIDs, []uint{f.unit}) {
		t.Errorf("FindCourseAndUnitIDsBySubject() = %+v, %v", ids, err)
	}

	inventory, err := f.ctx.FindContentInventory(ctx)
	if err != nil || inventory.TotalUnits != 1 ||
		!slices.Equal(inventory.UnitIDsWithQuestions, []uint{f.unit}) {
		t.Errorf("FindContentInventory() = %+v, %v", inventory, err)
	}
}

func testPublicErrors(t *testing.T) {
	f := newFixture(t)

	_, err := f.ctx.FindQuestionForAnswer(t.Context(), f.unit, f.question, f.choice+1000)
	if !errors.Is(err, curriculum.ErrAnswerChoiceNotFound) {
		t.Errorf("error = %v, want %v", err, curriculum.ErrAnswerChoiceNotFound)
	}

	_, err = f.ctx.FindQuestionForAnswer(t.Context(), f.unit+1000, f.question, f.choice)
	if !errors.Is(err, curriculum.ErrAnswerQuestionNotFound) {
		t.Errorf("error = %v, want %v", err, curriculum.ErrAnswerQuestionNotFound)
	}
}
