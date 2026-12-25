// Package repository は teacher-permission Context の Repository Interface を定義します。
package repository

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

// TeacherPermissionRecord は、教員1人の権限と、一覧・詳細に表示する付帯情報です。
// 権限レコードの無い教員も表します。その場合 Permission は nil です。
type TeacherPermissionRecord struct {
	TeacherID       uint
	Permission      *entity.TeacherPermission
	TeacherName     string
	TeacherNameKana string
}

// PermissionRef は、所属校を問わず参照する権限の値です。氏名・版は含みません。
type PermissionRef struct {
	ID                  uint
	GradeScope          valueobject.GradeScope
	ManageOtherTeachers valueobject.ManageOtherTeachersFlag
}

// TeacherPermissionRepository は教員の権限の永続化を担います。
// 更新してよいかの判断は行いません（Domain Service の責務です）。
type TeacherPermissionRepository interface {
	// ListBySchool は、同校の有効な教員を name_kana 昇順で返します。
	// 権限レコードの無い教員も含み、totalCount は絞り込みに一致する総件数です。
	ListBySchool(
		ctx context.Context, highSchoolID uint, page, perPage int,
	) (records []TeacherPermissionRecord, totalCount int, err error)

	// FindByTeacherID は、同校の有効な教員を返します。権限レコードが無くても返し、
	// 教員が見つからなければ nil, nil を返します。
	FindByTeacherID(
		ctx context.Context, highSchoolID, teacherID uint,
	) (*TeacherPermissionRecord, error)

	// Update は権限を更新します。permission.LockVersion が現在の版と一致しない場合は
	// domainerror.ErrOptimisticLockConflict を返します。
	Update(ctx context.Context, permission *entity.TeacherPermission) error

	// FindGradeScopeByTeacherID は、所属校を問わず grade_scope を返します。レコードが無ければ nil, nil です。
	FindGradeScopeByTeacherID(ctx context.Context, teacherID uint) (*valueobject.GradeScope, error)

	// FindManageOtherTeachersByTeacherID は、所属校を問わず manage_other_teachers を返します。
	// レコードが無ければ false, nil です。
	FindManageOtherTeachersByTeacherID(ctx context.Context, teacherID uint) (bool, error)

	// FindPermissionByTeacherID は、所属校を問わず権限を返します。レコードが無ければ nil, nil です。
	FindPermissionByTeacherID(ctx context.Context, teacherID uint) (*PermissionRef, error)
}
