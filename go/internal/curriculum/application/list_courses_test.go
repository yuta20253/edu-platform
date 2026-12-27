package application_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// listFixture は、2つの科目のコースを持つデータです。
type listFixture struct {
	tx            *gorm.DB
	svc           *application.Service
	mathName      string
	math, english uint
}

func newListFixture(t *testing.T) listFixture {
	t.Helper()

	tx := setupTx(t)
	f := listFixture{tx: tx, svc: application.NewService(tx), mathName: "数学" + testdb.Unique(t)}
	f.math = insertCourse(t, tx, insertSubject(t, tx, f.mathName))
	f.english = insertCourse(t, tx, insertSubject(t, tx, "英語"+testdb.Unique(t)))

	return f
}

func (f listFixture) ids(t *testing.T, subject string) []uint {
	t.Helper()

	got, err := f.svc.ListCourses(t.Context(), subject)
	if err != nil {
		t.Fatalf("ListCourses(%q) error = %v, want nil", subject, err)
	}
	ids := make([]uint, 0, len(got))
	for _, c := range got {
		ids = append(ids, c.ID)
	}
	slices.Sort(ids)

	return ids
}

func TestListCourses(t *testing.T) {
	t.Run("科目名が未指定のとき全件取得の検索を呼ぶこと", testListAll)
	t.Run("科目名が指定されたとき絞り込みの検索を呼ぶこと", testListBySubject)
	t.Run("空文字・空白のみの科目名を未指定として扱うこと", testListBlankSubject)
	t.Run("コースが0件のとき空のスライスを返すこと", testListEmpty)
	t.Run("単元が入れ子で返ること", testListUnits)
	t.Run("DeletedAt・CreatedAt・UpdatedAtが保持されること", testListTimestamps)
	t.Run("検索が失敗した場合にエラーを返すこと", testListError)
}

func testListAll(t *testing.T) {
	f := newListFixture(t)

	if got, want := f.ids(t, ""), []uint{f.math, f.english}; !slices.Equal(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
}

func testListBySubject(t *testing.T) {
	f := newListFixture(t)

	if got, want := f.ids(t, f.mathName), []uint{f.math}; !slices.Equal(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
}

func testListBlankSubject(t *testing.T) {
	f := newListFixture(t)

	for _, subject := range []string{"", "  ", "　", " \t\n"} {
		if got, want := f.ids(t, subject), []uint{f.math, f.english}; !slices.Equal(got, want) {
			t.Errorf("subject=%q: ids = %v, want %v", subject, got, want)
		}
	}
}

func testListEmpty(t *testing.T) {
	svc := application.NewService(setupTx(t))

	for _, subject := range []string{"", "存在しない"} {
		got, err := svc.ListCourses(t.Context(), subject)
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("ListCourses(%q) = %#v, %v, want 空のスライス", subject, got, err)
		}
	}
}

func testListUnits(t *testing.T) {
	f := newListFixture(t)
	unit := insertUnit(t, f.tx, f.math, map[string]any{"unit_name": "方程式"})

	got, err := f.svc.ListCourses(t.Context(), "")
	if err != nil || len(got) != 2 {
		t.Fatalf("ListCourses() = %+v, %v, want 2件", got, err)
	}
	for _, c := range got {
		if c.ID == f.math {
			if len(c.Units) != 1 || c.Units[0].ID != unit || c.Units[0].CourseID != f.math ||
				c.Units[0].UnitName != "方程式" {
				t.Errorf("単元 = %+v", c.Units)
			}

			continue
		}
		if c.Units == nil || len(c.Units) != 0 {
			t.Errorf("単元が無いコースの Units = %#v, want 空のスライス", c.Units)
		}
	}
}

func testListTimestamps(t *testing.T) {
	tx := setupTx(t)
	at := func(day int) time.Time { return time.Date(2026, 1, day, 1, 2, 3, 456000000, time.UTC) }
	times := map[string]any{"created_at": at(1), "updated_at": at(2), "deleted_at": at(3)}
	subject := insertSubject(t, tx, "数学"+testdb.Unique(t))
	course := insertCourse(t, tx, subject, times, map[string]any{
		"level_number": 3, "level_name": "応用", "description": "説明",
	})
	insertUnit(t, tx, course, times)

	got, err := application.NewService(tx).ListCourses(t.Context(), "")
	if err != nil || len(got) != 1 || len(got[0].Units) != 1 {
		t.Fatalf("ListCourses() = %+v, %v", got, err)
	}

	c, u := got[0], got[0].Units[0]
	if c.SubjectID == nil || *c.SubjectID != subject || c.LevelNumber != 3 || c.LevelName != "応用" ||
		c.Description == nil || *c.Description != "説明" {
		t.Errorf("コース = %+v", c)
	}
	if !c.CreatedAt.Equal(at(1)) || !c.UpdatedAt.Equal(at(2)) ||
		c.DeletedAt == nil || !c.DeletedAt.Equal(at(3)) {
		t.Errorf("コースの日時 = %v, %v, %v", c.CreatedAt, c.UpdatedAt, c.DeletedAt)
	}
	if !u.CreatedAt.Equal(at(1)) || !u.UpdatedAt.Equal(at(2)) ||
		u.DeletedAt == nil || !u.DeletedAt.Equal(at(3)) {
		t.Errorf("単元の日時 = %v, %v, %v", u.CreatedAt, u.UpdatedAt, u.DeletedAt)
	}
}

func testListError(t *testing.T) {
	db, want := mustClosedDB(t)
	svc := application.NewService(db)

	for _, subject := range []string{"", "数学"} {
		got, err := svc.ListCourses(t.Context(), subject)
		if got != nil || !errors.Is(err, want) {
			t.Errorf("ListCourses(%q) = %v, %v, want %v", subject, got, err, want)
		}
	}
}
