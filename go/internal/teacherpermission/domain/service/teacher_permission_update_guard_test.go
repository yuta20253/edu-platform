package service_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

func permission(t *testing.T, teacherID uint, manage bool) *entity.TeacherPermission {
	t.Helper()

	scope, err := valueobject.NewGradeScope("all_grades")
	if err != nil {
		t.Fatalf("NewGradeScope() error = %v", err)
	}

	p, err := entity.NewTeacherPermission(
		teacherID, teacherID, 100, scope, valueobject.NewManageOtherTeachersFlag(manage),
	)
	if err != nil {
		t.Fatalf("NewTeacherPermission() error = %v", err)
	}

	return p
}

func teacherOperator(p *entity.TeacherPermission) service.Operator {
	return service.Operator{Kind: service.OperatorKindTeacher, Permission: p}
}

func TestAuthorizeOperator(t *testing.T) {
	var guard service.TeacherPermissionUpdateGuard

	t.Run("権限があればnil", func(t *testing.T) {
		if err := guard.AuthorizeOperator(teacherOperator(permission(t, 1, true))); err != nil {
			t.Errorf("AuthorizeOperator() = %v, want nil", err)
		}
	})

	t.Run("権限が無ければErrPermissionDenied", func(t *testing.T) {
		err := guard.AuthorizeOperator(teacherOperator(permission(t, 1, false)))
		if !errors.Is(err, domainerrors.ErrPermissionDenied) {
			t.Errorf("AuthorizeOperator() = %v, want ErrPermissionDenied", err)
		}
	})

	t.Run("権限レコードが無ければErrPermissionDenied", func(t *testing.T) {
		err := guard.AuthorizeOperator(teacherOperator(nil))
		if !errors.Is(err, domainerrors.ErrPermissionDenied) {
			t.Errorf("AuthorizeOperator() = %v, want ErrPermissionDenied", err)
		}
	})
}

func TestProtectTarget(t *testing.T) {
	var guard service.TeacherPermissionUpdateGuard

	operator := teacherOperator(permission(t, 1, true))

	t.Run("自己更新はErrSelfUpdateNotAllowed", func(t *testing.T) {
		err := guard.ProtectTarget(operator, permission(t, 1, true), true)
		if !errors.Is(err, domainerrors.ErrSelfUpdateNotAllowed) {
			t.Errorf("ProtectTarget() = %v, want ErrSelfUpdateNotAllowed", err)
		}
	})

	t.Run("最後の有効教員はErrLastActiveTeacherProtected", func(t *testing.T) {
		err := guard.ProtectTarget(operator, permission(t, 2, true), false)
		if !errors.Is(err, domainerrors.ErrLastActiveTeacherProtected) {
			t.Errorf("ProtectTarget() = %v, want ErrLastActiveTeacherProtected", err)
		}
	})

	t.Run("抵触しなければnil", func(t *testing.T) {
		if err := guard.ProtectTarget(operator, permission(t, 2, true), true); err != nil {
			t.Errorf("ProtectTarget() = %v, want nil", err)
		}
	})
}

func TestGuard(t *testing.T) {
	var guard service.TeacherPermissionUpdateGuard

	t.Run("管理者は保護ルールを適用しない", func(t *testing.T) {
		admin := service.Operator{Kind: service.OperatorKindAdmin}

		if err := guard.AuthorizeOperator(admin); err != nil {
			t.Errorf("AuthorizeOperator() = %v, want nil", err)
		}
		// 校内で最後の有効教員であっても、判定しない
		if err := guard.ProtectTarget(admin, permission(t, 2, false), false); err != nil {
			t.Errorf("ProtectTarget() = %v, want nil", err)
		}
	})
}

func TestProtectTarget_order(t *testing.T) {
	var guard service.TeacherPermissionUpdateGuard

	t.Run("自己更新と最後の教員が両方当てはまる場合は自己更新が先", func(t *testing.T) {
		operator := teacherOperator(permission(t, 1, true))

		err := guard.ProtectTarget(operator, permission(t, 1, true), false)
		if !errors.Is(err, domainerrors.ErrSelfUpdateNotAllowed) {
			t.Errorf("ProtectTarget() = %v, want ErrSelfUpdateNotAllowed", err)
		}
	})

	t.Run("操作者の権限レコードが無ければErrPermissionDenied", func(t *testing.T) {
		err := guard.ProtectTarget(teacherOperator(nil), permission(t, 2, true), true)
		if !errors.Is(err, domainerrors.ErrPermissionDenied) {
			t.Errorf("ProtectTarget() = %v, want ErrPermissionDenied", err)
		}
	})
}
