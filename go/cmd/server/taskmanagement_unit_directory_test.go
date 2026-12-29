package main

import (
	"context"
	"slices"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

func TestTaskUnitDirectory(t *testing.T) {
	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Subjects, testdb.Courses, testdb.Units)
	tx := testdb.Begin(t, db)

	name := "教科" + testdb.Unique(t)
	subject := testdb.Insert(t, tx, testdb.Subjects, map[string]any{"name": name})
	course := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_number": 2, "level_name": "標準"})
	orphan := testdb.Insert(t, tx, testdb.Courses, map[string]any{"level_name": "基礎"})
	first := testdb.Insert(t, tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "方程式"})
	second := testdb.Insert(t, tx, testdb.Units,
		map[string]any{"course_id": orphan, "unit_name": "図形"})
	directory := newTaskUnitDirectory(curriculum.NewContext(tx, nil))
	ids := taskmanagement.NewUnitIDSet([]uint{first, second})

	for label, tt := range map[string]struct {
		ids  taskmanagement.UnitIDSet
		want bool
	}{
		"すべて存在": {ids, true},
		"空":     {taskmanagement.UnitIDSet{}, true},
		"一部が無い": {taskmanagement.NewUnitIDSet([]uint{first, 0}), false},
	} {
		got, err := directory.ExistsAll(t.Context(), tt.ids)
		if err != nil || got != tt.want {
			t.Errorf("%s: ExistsAll() = %v, %v, want %v", label, got, err, tt.want)
		}
	}

	want := []taskmanagement.UnitRef{
		{ID: first, CourseID: course, UnitName: "方程式",
			CourseLevelNumber: 2, CourseLevelName: "標準", CourseSubjectName: name},
		{ID: second, CourseID: orphan, UnitName: "図形",
			CourseLevelNumber: 1, CourseLevelName: "基礎"},
	}
	assertUnitRefs(t, directory.FindUnitsWithSubjectsByIDs, ids, want)
	// 一覧で使う取得は、教科を問い合わせない
	want[0].CourseSubjectName = ""
	assertUnitRefs(t, directory.FindUnitsByIDs, ids, want)

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := directory.ExistsAll(canceled, ids); err == nil {
		t.Error("ExistsAll() error = nil, want error")
	}
	if _, err := directory.FindUnitsByIDs(canceled, ids); err == nil {
		t.Error("FindUnitsByIDs() error = nil, want error")
	}
	if _, err := directory.FindUnitsWithSubjectsByIDs(canceled, ids); err == nil {
		t.Error("FindUnitsWithSubjectsByIDs() error = nil, want error")
	}
}

// assertUnitRefs は、find が ids の単元として want を返し、空の場合は空を返すことを確かめます。
func assertUnitRefs(
	t *testing.T,
	find func(context.Context, taskmanagement.UnitIDSet) ([]taskmanagement.UnitRef, error),
	ids taskmanagement.UnitIDSet, want []taskmanagement.UnitRef,
) {
	t.Helper()

	got, err := find(t.Context(), ids)
	if err != nil {
		t.Fatalf("単元の取得の error = %v", err)
	}
	slices.SortFunc(got, func(a, b taskmanagement.UnitRef) int { return int(a.ID) - int(b.ID) })
	if !slices.Equal(got, want) {
		t.Errorf("単元の取得 = %+v, want %+v", got, want)
	}

	empty, err := find(t.Context(), taskmanagement.UnitIDSet{})
	if err != nil || len(empty) != 0 {
		t.Errorf("単元の取得(空) = %v, %v", empty, err)
	}
}
