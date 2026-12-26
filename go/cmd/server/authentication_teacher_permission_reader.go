package main

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/authentication"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission"
)

// teacherPermissionFinder は、アダプタが使う teacher-permission の操作です。
// 本番では *teacherpermission.Context を渡します。
type teacherPermissionFinder interface {
	FindTeacherPermission(
		ctx context.Context,
		teacherID uint,
	) (*teacherpermission.TeacherPermissionView, error)
}

// teacherPermissionReader は、authentication へ渡す TeacherPermissionReader です。
type teacherPermissionReader struct {
	finder teacherPermissionFinder
}

func newTeacherPermissionReader(
	finder teacherPermissionFinder,
) authentication.TeacherPermissionReader {
	return &teacherPermissionReader{finder: finder}
}

// FindTeacherPermission は、教員の権限設定を返します。設定が無い場合は nil, nil です。
func (r *teacherPermissionReader) FindTeacherPermission(
	ctx context.Context,
	teacherID uint,
) (*authentication.TeacherPermissionSummary, error) {
	view, err := r.finder.FindTeacherPermission(ctx, teacherID)
	if err != nil {
		return nil, fmt.Errorf("教員の権限設定の取得に失敗しました: %w", err)
	}

	if view == nil {
		return nil, nil
	}

	return &authentication.TeacherPermissionSummary{
		ID:                  view.ID,
		GradeScope:          view.GradeScope,
		ManageOtherTeachers: view.ManageOtherTeachers,
	}, nil
}
