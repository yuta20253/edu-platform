package entity_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

func mustGradeScope(t *testing.T, raw string) valueobject.GradeScope {
	t.Helper()

	scope, err := valueobject.NewGradeScope(raw)
	if err != nil {
		t.Fatalf("NewGradeScope(%q) error = %v", raw, err)
	}

	return scope
}

func newPermission(t *testing.T, manage bool) *entity.TeacherPermission {
	t.Helper()

	p, err := entity.NewTeacherPermission(
		1, 10, 100, mustGradeScope(t, "own_grade"), valueobject.NewManageOtherTeachersFlag(manage),
	)
	if err != nil {
		t.Fatalf("NewTeacherPermission() error = %v", err)
	}

	return p
}

func TestNewTeacherPermission(t *testing.T) {
	t.Run("値を保持して生成できる", func(t *testing.T) {
		p := newPermission(t, true)

		if p.ID != 1 || p.TeacherID != 10 || p.HighSchoolID != 100 {
			t.Errorf("ID・TeacherID・HighSchoolID = %d・%d・%d, want 1・10・100",
				p.ID, p.TeacherID, p.HighSchoolID)
		}
		if p.GradeScope.String() != "own_grade" {
			t.Errorf("GradeScope = %q, want own_grade", p.GradeScope.String())
		}
		if !p.ManageOtherTeachers.CanManage() {
			t.Error("ManageOtherTeachers.CanManage() = false, want true")
		}
	})

	t.Run("TeacherIDが0ならエラー", func(t *testing.T) {
		p, err := entity.NewTeacherPermission(
			1, 0, 100, mustGradeScope(t, "own_grade"), valueobject.NewManageOtherTeachersFlag(true),
		)
		if err == nil {
			t.Fatalf("NewTeacherPermission() error = nil, want error")
		}
		if p != nil {
			t.Errorf("NewTeacherPermission() = %v, want nil", p)
		}
	})
}

func TestCanManageOtherTeachers(t *testing.T) {
	t.Run("trueとfalse", func(t *testing.T) {
		for _, manage := range []bool{true, false} {
			if got := newPermission(t, manage).CanManageOtherTeachers(); got != manage {
				t.Errorf("CanManageOtherTeachers() = %v, want %v", got, manage)
			}
		}
	})
}

func TestUpdateFields(t *testing.T) {
	t.Run("学年範囲と他教員管理権限を更新できる", func(t *testing.T) {
		p := newPermission(t, true)

		p.UpdateGradeScope(mustGradeScope(t, "all_grades"))
		p.UpdateManageOtherTeachers(valueobject.NewManageOtherTeachersFlag(false))

		if !p.GradeScope.IsAllGrades() {
			t.Errorf("GradeScope = %q, want all_grades", p.GradeScope.String())
		}
		if p.CanManageOtherTeachers() {
			t.Error("CanManageOtherTeachers() = true, want false")
		}
	})
}
