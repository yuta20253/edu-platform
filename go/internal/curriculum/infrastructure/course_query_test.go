package infrastructure_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

func courseIDs(rows []infrastructure.CourseRow) []uint {
	return idsOf(rows, func(r infrastructure.CourseRow) uint { return r.ID })
}

func searchIDs(rows []infrastructure.CourseWithSubjectRow) []uint {
	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}

	return ids
}

func TestFindAllCourses(t *testing.T) {
	t.Run("全件が返ること、単元が一括取得されること（コースが複数件でも単元のクエリが1回であること）",
		testFindAllCoursesPreload)
	t.Run("論理削除済みのコース・単元も返ること", testFindAllCoursesDeleted)
}

func testFindAllCoursesPreload(t *testing.T) {
	tx := setupTx(t)
	subject := insertSubject(t, tx, "数学"+testdb.Unique(t))
	first, second := insertCourse(t, tx, subject), insertCourse(t, tx, subject)
	units := []uint{insertUnit(t, tx, first), insertUnit(t, tx, second)}
	counted, queries := countQueries(tx)

	got, err := infrastructure.FindAllCourses(t.Context(), counted)
	if err != nil {
		t.Fatalf("FindAllCourses() error = %v, want nil", err)
	}

	if ids, want := courseIDs(got), []uint{first, second}; !slices.Equal(ids, want) {
		t.Fatalf("FindAllCourses() ids = %v, want %v", ids, want)
	}
	for _, course := range got {
		if len(course.Units) != 1 || !slices.Contains(units, course.Units[0].ID) ||
			course.Units[0].CourseID != course.ID {
			t.Errorf("course %d の単元 = %+v, want そのコースの1件", course.ID, course.Units)
		}
	}
	// コースの取得と単元の一括取得の2回
	if n := queries.Load(); n != 2 {
		t.Errorf("クエリの回数 = %d, want 2", n)
	}
}

func testFindAllCoursesDeleted(t *testing.T) {
	tx := setupTx(t)
	subject := insertSubject(t, tx, "数学"+testdb.Unique(t))
	course := insertCourse(t, tx, subject, deletedNow())
	unit := insertUnit(t, tx, course, deletedNow())

	got, err := infrastructure.FindAllCourses(t.Context(), tx)
	if err != nil {
		t.Fatalf("FindAllCourses() error = %v, want nil", err)
	}

	if len(got) != 1 || got[0].ID != course || got[0].DeletedAt == nil {
		t.Fatalf("FindAllCourses() = %+v, want 削除済みのコース1件", got)
	}
	if len(got[0].Units) != 1 || got[0].Units[0].ID != unit || got[0].Units[0].DeletedAt == nil {
		t.Errorf("単元 = %+v, want 削除済みの単元1件", got[0].Units)
	}
}

func TestFindCoursesBySubjectName(t *testing.T) {
	tx := setupTx(t)
	name := "数学" + testdb.Unique(t)
	math := insertSubject(t, tx, name)
	other := insertSubject(t, tx, name+"A")
	course := insertCourse(t, tx, math)
	deleted := insertCourse(t, tx, math, deletedNow())
	insertCourse(t, tx, other)
	unit := insertUnit(t, tx, course, deletedNow())

	t.Run("科目名の完全一致で絞られること、部分一致では絞られないこと", func(t *testing.T) {
		got, err := infrastructure.FindCoursesBySubjectName(t.Context(), tx, name)
		if err != nil {
			t.Fatalf("FindCoursesBySubjectName() error = %v, want nil", err)
		}

		if ids, want := courseIDs(got), []uint{course, deleted}; !slices.Equal(ids, want) {
			t.Fatalf("FindCoursesBySubjectName() ids = %v, want %v", ids, want)
		}
		for _, row := range got {
			if row.ID == course && (len(row.Units) != 1 || row.Units[0].ID != unit) {
				t.Errorf("単元 = %+v, want 削除済みの単元1件", row.Units)
			}
		}
	})

	t.Run("存在しない科目名で0件が返ること", func(t *testing.T) {
		got, err := infrastructure.FindCoursesBySubjectName(t.Context(), tx, "存在しない")
		if err != nil || len(got) != 0 {
			t.Errorf("FindCoursesBySubjectName() = %+v, %v, want 0件", got, err)
		}
	})
}

// searchFixture は、管理者向け検索のテストで使う科目とコースです。
type searchFixture struct {
	tx                     *gorm.DB
	math, english          uint
	algebra, geometry      uint
	grammar, deletedCourse uint
}

func newSearchFixture(t *testing.T) searchFixture {
	t.Helper()

	tx := setupTx(t)
	f := searchFixture{tx: tx}
	f.math = insertSubject(t, tx, "数学")
	f.english = insertSubject(t, tx, "英語")
	course := func(subject uint, name, description string, day int, extra ...map[string]any) uint {
		at := time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC)

		return insertCourse(t, tx, subject, append(extra, map[string]any{
			"level_name": name, "description": description, "created_at": at, "level_number": day,
		})...)
	}
	f.algebra = course(f.math, "B代数", "式の計算", 1)
	f.geometry = course(f.math, "C幾何", "図形の代わり", 3)
	f.grammar = course(f.english, "A文法", "grammar", 2)
	f.deletedCourse = course(f.math, "D代数", "削除済み", 4, deletedNow())

	return f
}

func (f searchFixture) search(
	t *testing.T, params infrastructure.SearchCoursesParams,
) ([]infrastructure.CourseWithSubjectRow, int64) {
	t.Helper()

	got, total, err := infrastructure.SearchCourses(t.Context(), f.tx, params)
	if err != nil {
		t.Fatalf("SearchCourses(%+v) error = %v, want nil", params, err)
	}

	return got, total
}

func TestSearchCourses(t *testing.T) {
	t.Run("論理削除済みのコースを除外すること、subject_id／q（level_name・descriptionへの部分一致）で"+
		"絞り込まれること、sort/orderで並び替えられること、ページングが正しく適用されること、"+
		"総件数が絞り込み後・ページング前の件数であること、PerPageの既定値・上限が丸め込まれること",
		testSearchCoursesAll)
	t.Run("検索語の記号を文字として扱う", testSearchCoursesEscape)
	t.Run("許可されない並び順は既定値にする", testSearchCoursesDefaultOrder)
}

func testSearchCoursesAll(t *testing.T) {
	f := newSearchFixture(t)

	t.Run("削除済みの除外と絞り込み", func(t *testing.T) { assertSearchFilters(t, f) })
	t.Run("並び替え", func(t *testing.T) { assertSearchSort(t, f) })
	t.Run("ページング", func(t *testing.T) { assertSearchPaging(t, f) })
	t.Run("科目の情報", func(t *testing.T) { assertSearchColumns(t, f) })
	t.Run("PerPageの丸め込み", assertSearchPerPage)
}

func assertSearchFilters(t *testing.T, f searchFixture) {
	t.Helper()

	tests := []struct {
		name    string
		subject *uint
		keyword string
		want    []uint
	}{
		{name: "条件なし", want: []uint{f.geometry, f.grammar, f.algebra}},
		{name: "科目", subject: &f.math, want: []uint{f.geometry, f.algebra}},
		{name: "level_name", keyword: "代数", want: []uint{f.algebra}},
		{name: "description", keyword: "図形", want: []uint{f.geometry}},
		{name: "level_nameとdescription", keyword: "代", want: []uint{f.geometry, f.algebra}},
		{name: "科目とkeyword", subject: &f.english, keyword: "代", want: []uint{}},
		{name: "空白のみは無視", keyword: " 　", want: []uint{f.geometry, f.grammar, f.algebra}},
	}

	for _, tt := range tests {
		got, total := f.search(t, infrastructure.SearchCoursesParams{
			SubjectID: tt.subject, Keyword: tt.keyword,
		})
		if ids := searchIDs(got); !slices.Equal(ids, tt.want) || total != int64(len(tt.want)) {
			t.Errorf("%s: ids = %v, total = %d, want %v", tt.name, ids, total, tt.want)
		}
	}
}

func assertSearchSort(t *testing.T, f searchFixture) {
	t.Helper()

	tests := []struct {
		sort, order string
		want        []uint
	}{
		{sort: "level_name", order: "asc", want: []uint{f.grammar, f.algebra, f.geometry}},
		{sort: "level_name", order: "desc", want: []uint{f.geometry, f.algebra, f.grammar}},
		{sort: "created_at", order: "asc", want: []uint{f.algebra, f.grammar, f.geometry}},
		{sort: "id", order: "desc", want: []uint{f.grammar, f.geometry, f.algebra}},
	}

	for _, tt := range tests {
		got, _ := f.search(t, infrastructure.SearchCoursesParams{Sort: tt.sort, Order: tt.order})
		if ids := searchIDs(got); !slices.Equal(ids, tt.want) {
			t.Errorf("%s %s: ids = %v, want %v", tt.sort, tt.order, ids, tt.want)
		}
	}
}

func assertSearchPaging(t *testing.T, f searchFixture) {
	t.Helper()

	tests := []struct {
		page int
		want []uint
	}{
		{page: 0, want: []uint{f.geometry, f.grammar}},
		{page: 1, want: []uint{f.geometry, f.grammar}},
		{page: 2, want: []uint{f.algebra}},
		{page: 3, want: []uint{}},
	}

	for _, tt := range tests {
		got, total := f.search(t, infrastructure.SearchCoursesParams{Page: tt.page, PerPage: 2})
		if ids := searchIDs(got); !slices.Equal(ids, tt.want) || total != 3 {
			t.Errorf("page=%d: ids = %v, total = %d, want %v, 3", tt.page, ids, total, tt.want)
		}
	}
}

func assertSearchColumns(t *testing.T, f searchFixture) {
	t.Helper()

	got, _ := f.search(t, infrastructure.SearchCoursesParams{Keyword: "B代数"})
	if len(got) != 1 {
		t.Fatalf("件数 = %d, want 1", len(got))
	}

	row := got[0]
	if row.ID != f.algebra || row.SubjectID == nil || *row.SubjectID != f.math ||
		row.SubjectName == nil || *row.SubjectName != "数学" || row.LevelNumber != 1 ||
		row.LevelName != "B代数" || row.Description == nil || *row.Description != "式の計算" ||
		!row.CreatedAt.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("row = %+v", row)
	}
}

func assertSearchPerPage(t *testing.T) {
	tx := setupTx(t)
	subject := insertSubject(t, tx, "数学"+testdb.Unique(t))
	for range 101 {
		insertCourse(t, tx, subject)
	}

	for perPage, want := range map[int]int{-1: 20, 0: 20, 1: 1, 100: 100, 101: 100} {
		got, total, err := infrastructure.SearchCourses(t.Context(), tx,
			infrastructure.SearchCoursesParams{PerPage: perPage})
		if err != nil || len(got) != want || total != 101 {
			t.Errorf("PerPage=%d: %d件, total=%d, err=%v, want %d件, 101",
				perPage, len(got), total, err, want)
		}
	}
}

func testSearchCoursesEscape(t *testing.T) {
	tx := setupTx(t)
	subject := insertSubject(t, tx, "数学"+testdb.Unique(t))
	ids := map[string]uint{}
	for _, name := range []string{"50%", "50X", "a_b", "axb", `a\b`, "ab", "a!b"} {
		ids[name] = insertCourse(t, tx, subject, map[string]any{"level_name": name})
	}

	for _, keyword := range []string{"50%", "a_b", `a\b`, "a!b"} {
		got, total, err := infrastructure.SearchCourses(t.Context(), tx,
			infrastructure.SearchCoursesParams{Keyword: keyword})
		if err != nil || total != 1 || len(got) != 1 || got[0].ID != ids[keyword] {
			t.Errorf("keyword=%q: rows = %+v, total = %d, err = %v", keyword, got, total, err)
		}
	}
}

func testSearchCoursesDefaultOrder(t *testing.T) {
	f := newSearchFixture(t)
	want := []uint{f.geometry, f.grammar, f.algebra} // created_at の降順

	for _, p := range []infrastructure.SearchCoursesParams{
		{},
		{Sort: "level_number", Order: "up"},
		{Sort: "id; DROP TABLE courses", Order: "asc, id"},
	} {
		got, _ := f.search(t, p)
		if ids := searchIDs(got); !slices.Equal(ids, want) {
			t.Errorf("%+v: ids = %v, want %v", p, ids, want)
		}
	}
}

func TestSearchCoursesTie(t *testing.T) {
	tx := setupTx(t)
	subject := insertSubject(t, tx, "数学"+testdb.Unique(t))
	var want []uint
	for range 3 {
		want = append(want, insertCourse(t, tx, subject, map[string]any{"level_name": "同じ"}))
	}

	got, _, err := infrastructure.SearchCourses(t.Context(), tx,
		infrastructure.SearchCoursesParams{Sort: "level_name", Order: "desc"})
	if err != nil || !slices.Equal(searchIDs(got), want) {
		t.Errorf("ids = %v, %v, want 同値は id の昇順 %v", searchIDs(got), err, want)
	}
}

func TestFindCourseByID(t *testing.T) {
	tx := setupTx(t)
	name := "数学" + testdb.Unique(t)
	subject := insertSubject(t, tx, name)
	course := insertCourse(t, tx, subject, deletedNow())

	t.Run("コース自体は論理削除済みでも取得できること、存在しない識別子でfound=falseが返ること",
		func(t *testing.T) {
			got, found, err := infrastructure.FindCourseByID(t.Context(), tx, course)
			if err != nil || !found {
				t.Fatalf("FindCourseByID() = %v, %v, want found", found, err)
			}
			if got.ID != course || got.SubjectName == nil || *got.SubjectName != name {
				t.Errorf("FindCourseByID() = %+v", got)
			}

			got, found, err = infrastructure.FindCourseByID(t.Context(), tx, course+1000)
			if err != nil || found || got != nil {
				t.Errorf("FindCourseByID(存在しない) = %v, %v, %v, want nil, false, nil",
					got, found, err)
			}
		})
}

// searchCall は、検索関数を1つ呼び、取得できた件数を返します。
type searchCall struct {
	name string
	call func(ctx context.Context, db *gorm.DB) (int, error)
}

// searchSeed は、各検索関数が1件以上を返すためのデータの識別子です。
type searchSeed struct {
	subjectName    string
	subject        uint
	course         uint
	unit, question uint
	choice         uint
}

func newSearchSeed(t *testing.T, tx *gorm.DB) searchSeed {
	t.Helper()

	s := searchSeed{subjectName: "数学" + testdb.Unique(t)}
	s.subject = insertSubject(t, tx, s.subjectName)
	s.course = insertCourse(t, tx, s.subject)
	s.unit = insertUnit(t, tx, s.course)
	s.question = insertQuestion(t, tx, s.unit)
	s.choice = insertChoice(t, tx, s.question, 1)

	return s
}

func boolCount(found bool) int {
	if found {
		return 1
	}

	return 0
}

func courseSearchCalls(s searchSeed) []searchCall {
	return []searchCall{
		{"FindAllCourses", func(ctx context.Context, db *gorm.DB) (int, error) {
			rows, err := infrastructure.FindAllCourses(ctx, db)

			return len(rows), err
		}},
		{"FindCoursesBySubjectName", func(ctx context.Context, db *gorm.DB) (int, error) {
			rows, err := infrastructure.FindCoursesBySubjectName(ctx, db, s.subjectName)

			return len(rows), err
		}},
		{"SearchCourses", func(ctx context.Context, db *gorm.DB) (int, error) {
			rows, _, err := infrastructure.SearchCourses(ctx, db,
				infrastructure.SearchCoursesParams{})

			return len(rows), err
		}},
		{"FindCourseByID", func(ctx context.Context, db *gorm.DB) (int, error) {
			_, found, err := infrastructure.FindCourseByID(ctx, db, s.course)

			return boolCount(found), err
		}},
	}
}

func allSearchCalls(s searchSeed) []searchCall {
	return slices.Concat(courseSearchCalls(s), unitSearchCalls(s), questionSearchCalls(s))
}

func TestSearchFunctionsUseTx(t *testing.T) {
	t.Run("gormtx.DBFromContextで接続を取得すること（トランザクションの内側から呼ばれた場合に同じ接続を使うこと）",
		testSearchFunctionsInTx)
}

func testSearchFunctionsInTx(t *testing.T) {
	db := testdb.Open(t)
	createTables(t, db)
	errRollback := errors.New("rollback") // fn から返してロールバックさせる

	err := gormtx.RunInTx(t.Context(), db, func(ctx context.Context, tx *gorm.DB) error {
		for _, c := range allSearchCalls(newSearchSeed(t, tx)) {
			// 通常の接続 db を渡しても、ctx のトランザクションを使うため未コミットの行が見える
			if n, err := c.call(ctx, db); err != nil || n == 0 {
				t.Errorf("%s() = %d件, %v, want 未コミットの行が見える", c.name, n, err)
			}
		}

		return errRollback
	})
	if !errors.Is(err, errRollback) {
		t.Fatalf("RunInTx() error = %v, want %v", err, errRollback)
	}
}

func TestSearchFunctionsDBError(t *testing.T) {
	db, want := mustClosedDB(t)

	for _, c := range allSearchCalls(searchSeed{subjectName: "数学", course: 1, unit: 1,
		question: 1, choice: 1}) {
		t.Run(c.name, func(t *testing.T) {
			n, err := c.call(t.Context(), db)
			if n != 0 || !errors.Is(err, want) || err == want {
				t.Errorf("%s() = %d件, %v, want %%wで包んだ%v", c.name, n, err, want)
			}
		})
	}
}

func TestCourseWithoutSubject(t *testing.T) {
	tx := setupTx(t)
	course := insert(t, tx, testdb.Courses, map[string]any{"level_name": "科目なし"})

	rows, total, err := infrastructure.SearchCourses(t.Context(), tx,
		infrastructure.SearchCoursesParams{})
	if err != nil || total != 1 || len(rows) != 1 || rows[0].SubjectID != nil {
		t.Errorf("SearchCourses() = %+v, %d, %v, want 科目なしの1件", rows, total, err)
	}

	row, found, err := infrastructure.FindCourseByID(t.Context(), tx, course)
	if err != nil || !found || row.SubjectName != nil {
		t.Errorf("FindCourseByID() = %+v, %v, %v, want 科目なしのコース", row, found, err)
	}
}
