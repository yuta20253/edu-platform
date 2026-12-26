package application_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// adminFixture は、数学の2コースと、英語の1コース、削除済みの1コースを持つデータです。
type adminFixture struct {
	tx                           *gorm.DB
	svc                          *application.Service
	math, english                uint
	algebra, geometry, grammar   uint
	unit, emptyUnit, deletedUnit uint // algebra の単元
	question, second             uint // unit の問題
}

func newAdminFixture(t *testing.T) adminFixture {
	t.Helper()

	tx := setupTx(t)
	f := adminFixture{tx: tx, svc: application.NewService(tx)}
	f.math = insertSubject(t, tx, "数学")
	f.english = insertSubject(t, tx, "英語")
	course := func(subject uint, name string, level, day int, extra ...map[string]any) uint {
		return insertCourse(t, tx, subject, append(extra, map[string]any{
			"level_name": name, "level_number": level, "description": name + "の説明",
			"created_at": time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC),
		})...)
	}
	f.algebra = course(f.math, "B代数", 1, 1)
	f.geometry = course(f.math, "C幾何", 2, 3)
	f.grammar = course(f.english, "A文法", 3, 2)
	course(f.math, "D削除", 4, 4, deletedNow())

	f.unit = insertUnit(t, tx, f.algebra, map[string]any{"unit_name": "方程式"})
	f.emptyUnit = insertUnit(t, tx, f.algebra, map[string]any{"unit_name": "関数"})
	f.deletedUnit = insertUnit(t, tx, f.algebra, deletedNow())
	f.question = insertQuestion(t, tx, f.unit, map[string]any{
		"question_text": "問1", "correct_answer": "2",
	})
	f.second = insertQuestion(t, tx, f.unit, map[string]any{"question_text": "問2"})
	insertQuestion(t, tx, f.unit, deletedNow())
	insertQuestion(t, tx, f.deletedUnit)

	return f
}

func (f adminFixture) search(
	t *testing.T, params application.SearchCoursesParams,
) ([]uint, int64, []application.CourseSummary) {
	t.Helper()

	got, total, err := f.svc.SearchCourses(t.Context(), params)
	if err != nil {
		t.Fatalf("SearchCourses(%+v) error = %v", params, err)
	}
	ids := make([]uint, 0, len(got))
	for _, c := range got {
		ids = append(ids, c.ID)
	}

	return ids, total, got
}

func TestSearchCourses(t *testing.T) {
	t.Run("SubjectID・Keywordで絞り込まれること", testSearchAdminFilter)
	t.Run("Sort・Orderに従って並び替えられること", testSearchAdminSort)
	t.Run("単元数・問題数が正しく合成されること（該当する単元・問題がないコースは0になること）",
		testSearchAdminCounts)
	t.Run("PerPageが0以下のとき20、101以上のとき100に丸められること", testSearchAdminPerPage)
	t.Run("総件数（ページング前）が正しく返ること", testSearchAdminTotal)
	t.Run("検索・集計のいずれかが失敗した場合にエラーを返すこと", testSearchAdminError)
}

func testSearchAdminFilter(t *testing.T) {
	f := newAdminFixture(t)

	ids, _, _ := f.search(t, application.SearchCoursesParams{SubjectID: &f.math})
	if want := []uint{f.geometry, f.algebra}; !slices.Equal(ids, want) {
		t.Errorf("SubjectID: ids = %v, want %v", ids, want)
	}

	ids, _, _ = f.search(t, application.SearchCoursesParams{Keyword: "幾何"})
	if want := []uint{f.geometry}; !slices.Equal(ids, want) {
		t.Errorf("Keyword: ids = %v, want %v", ids, want)
	}
}

func testSearchAdminSort(t *testing.T) {
	f := newAdminFixture(t)

	ids, _, _ := f.search(t, application.SearchCoursesParams{Sort: "level_name", Order: "asc"})
	if want := []uint{f.grammar, f.algebra, f.geometry}; !slices.Equal(ids, want) {
		t.Errorf("level_name asc: ids = %v, want %v", ids, want)
	}
}

func testSearchAdminCounts(t *testing.T) {
	f := newAdminFixture(t)

	_, _, got := f.search(t, application.SearchCoursesParams{SubjectID: &f.math})
	want := []application.CourseSummary{
		{ID: f.geometry, SubjectID: f.math, SubjectName: "数学", LevelNumber: 2, LevelName: "C幾何"},
		{ID: f.algebra, SubjectID: f.math, SubjectName: "数学", LevelNumber: 1, LevelName: "B代数",
			UnitsCount: 2, QuestionsCount: 2},
	}
	if len(got) != len(want) {
		t.Fatalf("courses = %+v", got)
	}
	for i := range want {
		want[i].CreatedAt = got[i].CreatedAt
		if got[i] != want[i] || got[i].CreatedAt.IsZero() {
			t.Errorf("courses[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func testSearchAdminPerPage(t *testing.T) {
	tx := setupTx(t)
	svc := application.NewService(tx)
	subject := insertSubject(t, tx, "数学"+testdb.Unique(t))
	for range 101 {
		insertCourse(t, tx, subject)
	}

	for perPage, want := range map[int]int{-1: 20, 0: 20, 100: 100, 101: 100} {
		got, _, err := svc.SearchCourses(t.Context(),
			application.SearchCoursesParams{PerPage: perPage})
		if err != nil || len(got) != want {
			t.Errorf("PerPage=%d: %d件, %v, want %d件", perPage, len(got), err, want)
		}
	}
}

func testSearchAdminTotal(t *testing.T) {
	f := newAdminFixture(t)

	for page, want := range map[int]int{1: 2, 2: 1, 3: 0} {
		ids, total, got := f.search(t, application.SearchCoursesParams{Page: page, PerPage: 2})
		if len(ids) != want || total != 3 || got == nil {
			t.Errorf("page=%d: %d件, total=%d, want %d件, 3", page, len(ids), total, want)
		}
	}
}

// failingData は、特定の問い合わせだけが失敗する Service と、そのデータです。
type failingData struct {
	svc                            *application.Service
	want                           error
	course, unit, question, choice uint
}

// newFailingData は、match に当てはまる問い合わせだけが失敗する Service を返します。
func newFailingData(t *testing.T, match func(*gorm.DB) bool) failingData {
	t.Helper()

	db := testdb.Open(t)
	createTables(t, db)
	tx := testdb.Begin(t, db)
	f := failingData{svc: application.NewService(tx), want: errors.New("問い合わせの失敗")}
	f.course = insertCourse(t, tx, insertSubject(t, tx, "数学"+testdb.Unique(t)))
	f.unit = insertUnit(t, tx, f.course)
	f.question = insertQuestion(t, tx, f.unit)
	f.choice = insertChoice(t, tx, f.question, 1)

	fail := func(q *gorm.DB) {
		if match(q) {
			_ = q.AddError(f.want)
		}
	}
	if err := db.Callback().Query().Before("gorm:query").Register("test:fail", fail); err != nil {
		t.Fatalf("コールバックの登録に失敗しました: %v", err)
	}
	if err := db.Callback().Row().Before("gorm:row").Register("test:fail", fail); err != nil {
		t.Fatalf("コールバックの登録に失敗しました: %v", err)
	}

	return f
}

func onTable(table string) func(*gorm.DB) bool {
	return func(q *gorm.DB) bool { return q.Statement.Table == table }
}

func testSearchAdminError(t *testing.T) {
	// courses は検索、units と questions は集計
	for _, table := range []string{"courses", "units", "questions"} {
		f := newFailingData(t, onTable(table))
		svc, want := f.svc, f.want

		got, total, err := svc.SearchCourses(t.Context(), application.SearchCoursesParams{})
		if got != nil || total != 0 || !errors.Is(err, want) {
			t.Errorf("%s: SearchCourses() = %+v, %d, %v, want %v", table, got, total, err, want)
		}
	}
}

func TestFindCourseDetail(t *testing.T) {
	f := newAdminFixture(t)

	t.Run("コースが存在する場合に詳細（単元ごとの問題数集計を含む）が返ること", func(t *testing.T) {
		got, found, err := f.svc.FindCourseDetail(t.Context(), f.algebra)
		want := application.CourseDetail{
			ID: f.algebra, SubjectID: f.math, SubjectName: "数学", LevelNumber: 1,
			LevelName: "B代数", Description: "B代数の説明",
			Units: []application.UnitSummary{
				{ID: f.unit, UnitName: "方程式", QuestionsCount: 2},
				{ID: f.emptyUnit, UnitName: "関数"},
			},
		}
		if err != nil || !found || !reflect.DeepEqual(got, want) {
			t.Errorf("FindCourseDetail() = %+v, %v, %v, want %+v", got, found, err, want)
		}
	})

	t.Run("コースが存在しない場合にfound=falseを返すこと", func(t *testing.T) {
		_, found, err := f.svc.FindCourseDetail(t.Context(), f.grammar+1000)
		if err != nil || found {
			t.Errorf("FindCourseDetail() found = %v, %v, want false", found, err)
		}
	})

	t.Run("単元が0件のとき空のスライスを返すこと", func(t *testing.T) {
		got, found, err := f.svc.FindCourseDetail(t.Context(), f.geometry)
		if err != nil || !found || got.Units == nil || len(got.Units) != 0 {
			t.Errorf("FindCourseDetail() = %#v, %v, %v", got.Units, found, err)
		}
	})
}

func TestFindUnitDetail(t *testing.T) {
	f := newAdminFixture(t)

	t.Run("courseID配下にunitIDが存在する場合に問題一覧（選択肢・ヒント・解説を含む）が返ること",
		func(t *testing.T) { assertFindUnitDetail(t, f) })

	assertNotFound := func(t *testing.T, courseID, unitID uint) {
		t.Helper()

		_, found, err := f.svc.FindUnitDetail(t.Context(), courseID, unitID)
		if err != nil || found {
			t.Errorf("FindUnitDetail() found = %v, %v, want false", found, err)
		}
	}
	t.Run("単元が存在しない場合にfound=falseを返すこと", func(t *testing.T) {
		assertNotFound(t, f.algebra, f.deletedUnit+1000)
	})
	t.Run("別のコースに属する単元IDを指定した場合にfound=falseを返すこと", func(t *testing.T) {
		assertNotFound(t, f.geometry, f.unit)
	})
}

func assertFindUnitDetail(t *testing.T, f adminFixture) {
	t.Helper()

	choice := insertChoice(t, f.tx, f.question, 1)
	hint := insertHint(t, f.tx, f.question, 1)
	explanation := insertExplanation(t, f.tx, f.question, "a")

	got, found, err := f.svc.FindUnitDetail(t.Context(), f.algebra, f.unit)
	want := application.UnitDetail{
		ID: f.unit, CourseID: f.algebra, UnitName: "方程式",
		Course: application.CourseRef{
			ID: f.algebra, SubjectID: f.math, SubjectName: "数学", LevelName: "B代数",
			LevelNumber: 1,
		},
		Questions: []application.QuestionDetail{
			{
				ID: f.question, QuestionText: "問1", CorrectAnswer: "2",
				Choices: []application.ChoiceDetail{
					{ID: choice, ChoiceNumber: 1, Text: "選択肢1"},
				},
				Hints:        []application.HintDetail{{ID: hint, StepNumber: 1, Text: "ヒント1"}},
				Explanations: []application.ExplanationDetail{{ID: explanation, Text: "解説a"}},
			},
			{
				ID: f.second, QuestionText: "問2", CorrectAnswer: "1",
				Choices:      []application.ChoiceDetail{},
				Hints:        []application.HintDetail{},
				Explanations: []application.ExplanationDetail{},
			},
		},
	}
	if err != nil || !found || !reflect.DeepEqual(got, want) {
		t.Errorf("FindUnitDetail() = %+v, %v, %v, want %+v", got, found, err, want)
	}
}

func TestAdminCourseDetailError(t *testing.T) {
	db, want := mustClosedDB(t)
	svc := application.NewService(db)

	_, courseFound, courseErr := svc.FindCourseDetail(t.Context(), 1)
	_, unitFound, unitErr := svc.FindUnitDetail(t.Context(), 1, 1)

	if courseFound || !errors.Is(courseErr, want) || unitFound || !errors.Is(unitErr, want) {
		t.Errorf("error = %v, %v, want %v", courseErr, unitErr, want)
	}
}

func TestLaterQueryError(t *testing.T) {
	// 先の問い合わせは成功し、後の問い合わせだけが失敗する
	tests := []struct {
		name  string
		match func(*gorm.DB) bool
		call  func(f failingData) error
	}{
		{"コースの詳細の単元", onTable("units"), func(f failingData) error {
			_, _, err := f.svc.FindCourseDetail(t.Context(), f.course)

			return err
		}},
		{"コースの詳細の問題数", onTable("questions"), func(f failingData) error {
			_, _, err := f.svc.FindCourseDetail(t.Context(), f.course)

			return err
		}},
		{"問題一覧の単元", onTable("units"), func(f failingData) error {
			_, err := f.svc.FindUnitQuestions(t.Context(), f.unit)

			return err
		}},
		{"解答の登録の問題", onTable("questions"), func(f failingData) error {
			_, err := f.svc.FindQuestionForAnswer(t.Context(), f.unit, f.question, f.choice)

			return err
		}},
		{"解答の更新の問題", onTable("questions"), func(f failingData) error {
			_, err := f.svc.FindQuestionForAnswerUpdate(t.Context(), f.question, f.choice)

			return err
		}},
		{"在庫の問題を持つ単元", func(q *gorm.DB) bool { return q.Statement.Distinct },
			func(f failingData) error {
				_, err := f.svc.FindContentInventory(t.Context())

				return err
			}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFailingData(t, tt.match)

			if err := tt.call(f); !errors.Is(err, f.want) {
				t.Errorf("error = %v, want %v", err, f.want)
			}
		})
	}
}

// nullFixture は、科目も説明も無いコースと、番号も本文も無い子の行を持つデータです。
type nullFixture struct {
	svc                            *application.Service
	course, unit, question, choice uint
}

func newNullFixture(t *testing.T) nullFixture {
	t.Helper()

	tx := setupTx(t)
	f := nullFixture{svc: application.NewService(tx)}
	f.course = testdb.Insert(t, tx, testdb.Courses, map[string]any{"level_name": "科目なし"})
	f.unit = insertUnit(t, tx, f.course)
	f.question = insertQuestion(t, tx, f.unit)
	child := func(table testdb.Table, extra map[string]any) uint {
		extra["question_id"] = f.question

		return testdb.Insert(t, tx, table, extra)
	}
	f.choice = child(testdb.QuestionChoices, map[string]any{})
	child(testdb.QuestionHints, map[string]any{})
	child(testdb.QuestionExplanations, map[string]any{})

	return f
}

func TestNullValues(t *testing.T) {
	f := newNullFixture(t)

	t.Run("科目と説明の無いコースはゼロ値で返す", func(t *testing.T) { assertNullCourse(t, f) })
	t.Run("番号と本文の無い子の行はゼロ値で返す", func(t *testing.T) { assertNullChildren(t, f) })
}

func assertNullCourse(t *testing.T, f nullFixture) {
	t.Helper()

	courses, _, err := f.svc.SearchCourses(t.Context(), application.SearchCoursesParams{})
	if err != nil || len(courses) != 1 || courses[0].SubjectID != 0 || courses[0].SubjectName != "" {
		t.Errorf("SearchCourses() = %+v, %v", courses, err)
	}

	course, found, err := f.svc.FindCourseDetail(t.Context(), f.course)
	if err != nil || !found || course.SubjectID != 0 || course.SubjectName != "" ||
		course.Description != "" {
		t.Errorf("FindCourseDetail() = %+v, %v, %v", course, found, err)
	}

	unit, found, err := f.svc.FindUnitDetail(t.Context(), f.course, f.unit)
	if err != nil || !found || unit.Course.SubjectID != 0 || unit.Course.SubjectName != "" {
		t.Errorf("FindUnitDetail() = %+v, %v, %v", unit.Course, found, err)
	}
}

func assertNullChildren(t *testing.T, f nullFixture) {
	t.Helper()

	unit, _, err := f.svc.FindUnitDetail(t.Context(), f.course, f.unit)
	if err != nil || len(unit.Questions) != 1 {
		t.Fatalf("FindUnitDetail() = %+v, %v", unit, err)
	}
	q := unit.Questions[0]
	if len(q.Choices) != 1 || q.Choices[0].ChoiceNumber != 0 || q.Choices[0].Text != "" ||
		len(q.Hints) != 1 || q.Hints[0].StepNumber != 0 || q.Hints[0].Text != "" ||
		len(q.Explanations) != 1 || q.Explanations[0].Text != "" {
		t.Errorf("問題 = %+v", q)
	}

	questions, err := f.svc.FindUnitQuestions(t.Context(), f.unit)
	if err != nil || len(questions) != 1 || len(questions[0].Choices) != 1 ||
		questions[0].Choices[0].ChoiceNumber != nil || questions[0].Choices[0].ChoiceText != nil {
		t.Errorf("FindUnitQuestions() = %+v, %v", questions, err)
	}

	target, err := f.svc.FindQuestionForAnswer(t.Context(), f.unit, f.question, f.choice)
	if err != nil || target.SelectedChoiceNumber != 0 {
		t.Errorf("FindQuestionForAnswer() = %+v, %v", target, err)
	}
}
