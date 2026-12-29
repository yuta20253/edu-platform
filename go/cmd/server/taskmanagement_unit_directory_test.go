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
	directory := newTaskUnitDirectory(curriculum.NewContext(tx))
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

	got, err := directory.FindUnitsWithSubjectsByIDs(t.Context(), ids)
	if err != nil {
		t.Fatalf("FindUnitsWithSubjectsByIDs() error = %v", err)
	}
	slices.SortFunc(got, func(a, b taskmanagement.UnitRef) int { return int(a.ID) - int(b.ID) })
	want := []taskmanagement.UnitRef{
		{ID: first, CourseID: course, UnitName: "方程式",
			CourseLevelNumber: 2, CourseLevelName: "標準", CourseSubjectName: name},
		{ID: second, CourseID: orphan, UnitName: "図形",
			CourseLevelNumber: 1, CourseLevelName: "基礎"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("FindUnitsWithSubjectsByIDs() = %+v, want %+v", got, want)
	}

	// 一覧で使う取得は、教科を問い合わせない
	plain, err := directory.FindUnitsByIDs(t.Context(), ids)
	if err != nil {
		t.Fatalf("FindUnitsByIDs() error = %v", err)
	}
	slices.SortFunc(plain, func(a, b taskmanagement.UnitRef) int { return int(a.ID) - int(b.ID) })
	want[0].CourseSubjectName = ""
	if !slices.Equal(plain, want) {
		t.Errorf("FindUnitsByIDs() = %+v, want %+v", plain, want)
	}

	empty, err := directory.FindUnitsByIDs(t.Context(), taskmanagement.UnitIDSet{})
	if err != nil || len(empty) != 0 {
		t.Errorf("FindUnitsByIDs(空) = %v, %v", empty, err)
	}

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = directory.ExistsAll(canceled, ids); err == nil {
		t.Error("ExistsAll() error = nil, want error")
	}
	if _, err = directory.FindUnitsByIDs(canceled, ids); err == nil {
		t.Error("FindUnitsByIDs() error = nil, want error")
	}
	if _, err = directory.FindUnitsWithSubjectsByIDs(canceled, ids); err == nil {
		t.Error("FindUnitsWithSubjectsByIDs() error = nil, want error")
	}
}
