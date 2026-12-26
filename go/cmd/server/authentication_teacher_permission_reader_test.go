package main

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission"
)

// fakePermissionFinder は、呼び出された教員のIDを記録し、用意した結果を返します。
type fakePermissionFinder struct {
	view       *teacherpermission.TeacherPermissionView
	err        error
	teacherIDs []uint
}

func (f *fakePermissionFinder) FindTeacherPermission(
	_ context.Context, teacherID uint,
) (*teacherpermission.TeacherPermissionView, error) {
	f.teacherIDs = append(f.teacherIDs, teacherID)

	return f.view, f.err
}

func TestTeacherPermissionReader(t *testing.T) {
	t.Run("権限を変換して返す", func(t *testing.T) {
		finder := &fakePermissionFinder{view: &teacherpermission.TeacherPermissionView{
			ID: 3, GradeScope: "own_grade", ManageOtherTeachers: true,
		}}

		got, err := newTeacherPermissionReader(finder).FindTeacherPermission(context.Background(), 7)

		want := &authentication.TeacherPermissionSummary{
			ID: 3, GradeScope: "own_grade", ManageOtherTeachers: true,
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("FindTeacherPermission() = %+v, %v, want %+v", got, err, want)
		}

		if !reflect.DeepEqual(finder.teacherIDs, []uint{7}) {
			t.Errorf("呼び出しの teacherID = %v, want [7]", finder.teacherIDs)
		}
	})

	t.Run("権限設定が無い場合はnil", func(t *testing.T) {
		got, err := newTeacherPermissionReader(&fakePermissionFinder{}).
			FindTeacherPermission(context.Background(), 7)

		if err != nil || got != nil {
			t.Errorf("FindTeacherPermission() = %+v, %v, want nil, nil", got, err)
		}
	})

	t.Run("取得の失敗を返す", func(t *testing.T) {
		failure := errors.New("db error")

		got, err := newTeacherPermissionReader(&fakePermissionFinder{err: failure}).
			FindTeacherPermission(context.Background(), 7)

		if got != nil || !errors.Is(err, failure) {
			t.Errorf("FindTeacherPermission() = %+v, %v, want nil, %v", got, err, failure)
		}
	})
}
