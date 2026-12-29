package contextadapter_test

import (
	"cmp"
	"slices"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

var _ application.UnitDirectory = (*contextadapter.UnitDirectory)(nil)

type units struct {
	tx                    *gorm.DB
	course, unit, deleted uint
}

// newUnits は、コースと、その単元と論理削除済みの単元を用意します。
func newUnits(t *testing.T) units {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Units)
	tx := testdb.Begin(t, db)
	subject := testdb.Insert(t, tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_number": 3, "level_name": "応用"})

	return units{
		tx: tx, course: course,
		unit: testdb.Insert(t, tx, testdb.Units,
			map[string]any{"course_id": course, "unit_name": "方程式"}),
		deleted: testdb.Insert(t, tx, testdb.Units, map[string]any{
			"course_id": course, "unit_name": "削除済み", "deleted_at": time.Now().UTC(),
		}),
	}
}

func TestUnitDirectory_ExistsAll(t *testing.T) {
	u := newUnits(t)
	directory := contextadapter.NewUnitDirectory(curriculum.NewContext(u.tx, nil))

	for name, tt := range map[string]struct {
		ids  application.UnitIDSet
		want bool
	}{
		"すべて存在":   {application.UnitIDSet{u.unit, u.deleted}, true},
		"存在しないID": {application.UnitIDSet{u.unit, 0}, false},
		"重複":      {application.UnitIDSet{u.unit, u.unit}, false},
	} {
		got, err := directory.ExistsAll(t.Context(), tt.ids)
		if err != nil || got != tt.want {
			t.Errorf("%s: ExistsAll() = %v, %v, want %v", name, got, err, tt.want)
		}
	}

	if _, err := directory.ExistsAll(canceled(), application.UnitIDSet{u.unit}); err == nil {
		t.Error("ExistsAll() error = nil, want error")
	}
}

func TestUnitDirectory_FindUnitsByIDs(t *testing.T) {
	u := newUnits(t)
	directory := contextadapter.NewUnitDirectory(curriculum.NewContext(u.tx, nil))

	got, err := directory.FindUnitsByIDs(t.Context(), application.UnitIDSet{u.unit, u.deleted})
	if err != nil {
		t.Fatalf("FindUnitsByIDs() error = %v", err)
	}
	want := []application.UnitRef{
		{ID: u.unit, CourseID: u.course, UnitName: "方程式",
			CourseLevelNumber: 3, CourseLevelName: "応用"},
		{ID: u.deleted, CourseID: u.course, UnitName: "削除済み",
			CourseLevelNumber: 3, CourseLevelName: "応用"},
	}
	slices.SortFunc(got, func(a, b application.UnitRef) int { return cmp.Compare(a.ID, b.ID) })
	if !slices.Equal(got, want) {
		t.Errorf("FindUnitsByIDs() = %+v, want %+v", got, want)
	}

	// 空の指定では問い合わせないため、取り消し済みの ctx でも成功する
	for _, ids := range []application.UnitIDSet{nil, {}} {
		got, err = directory.FindUnitsByIDs(canceled(), ids)
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("FindUnitsByIDs(%v) = %#v, %v, want 空のスライス", ids, got, err)
		}
	}

	if _, err = directory.FindUnitsByIDs(canceled(), application.UnitIDSet{u.unit}); err == nil {
		t.Error("FindUnitsByIDs() error = nil, want error")
	}
}
