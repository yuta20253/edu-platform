package gormrepo

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

// FindGradeScopeByTeacherID は、所属校を問わず grade_scope を返します。
func (r *teacherPermissionRepository) FindGradeScopeByTeacherID(
	ctx context.Context,
	teacherID uint,
) (*valueobject.GradeScope, error) {
	m, err := r.findModel(ctx, teacherID)
	if err != nil || m == nil {
		return nil, err
	}

	scope, err := toGradeScope(m.GradeScope)
	if err != nil {
		return nil, err
	}

	return &scope, nil
}

// FindManageOtherTeachersByTeacherID は、所属校を問わず manage_other_teachers を返します。
func (r *teacherPermissionRepository) FindManageOtherTeachersByTeacherID(
	ctx context.Context,
	teacherID uint,
) (bool, error) {
	m, err := r.findModel(ctx, teacherID)
	if err != nil || m == nil {
		return false, err
	}

	return m.ManageOtherTeachers, nil
}

// FindPermissionByTeacherID は、所属校を問わず権限を返します。
func (r *teacherPermissionRepository) FindPermissionByTeacherID(
	ctx context.Context,
	teacherID uint,
) (*repository.PermissionRef, error) {
	m, err := r.findModel(ctx, teacherID)
	if err != nil || m == nil {
		return nil, err
	}

	scope, err := toGradeScope(m.GradeScope)
	if err != nil {
		return nil, err
	}

	return &repository.PermissionRef{
		ID:                  m.ID,
		GradeScope:          scope,
		ManageOtherTeachers: valueobject.NewManageOtherTeachersFlag(m.ManageOtherTeachers),
	}, nil
}
