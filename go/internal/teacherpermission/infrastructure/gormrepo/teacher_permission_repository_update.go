package gormrepo

import (
	"context"
	"fmt"

	"gorm.io/plugin/optimisticlock"

	"github.com/yuta20253/edu-platform/go/internal/shared/domainerror"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
)

// Update は、grade_scope・manage_other_teachers を更新します。
// 列を Select で明示するのは、structの Updates がゼロ値（own_grade=0・false）を更新しないためです。
// lock_version は optimisticlock.Version が WHERE の条件に加え、成功時に1つ進めます。
// Select で列を絞ると進める式まで除かれるため、lock_version も Select に含めます（値は式で上書きされます）。
func (r *teacherPermissionRepository) Update(
	ctx context.Context,
	permission *entity.TeacherPermission,
) error {
	scope, err := toGradeScopeColumn(permission.GradeScope)
	if err != nil {
		return err
	}

	m := TeacherPermissionModel{
		ID:                  permission.ID,
		GradeScope:          scope,
		ManageOtherTeachers: permission.ManageOtherTeachers.CanManage(),
		LockVersion:         optimisticlock.Version{Int64: int64(permission.LockVersion), Valid: true},
	}

	result := gormtx.DBFromContext(ctx, r.db).
		Model(&m).
		Select("grade_scope", "manage_other_teachers", "lock_version").
		Updates(m)
	if result.Error != nil {
		return fmt.Errorf("教員の権限の更新に失敗しました: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return domainerror.ErrOptimisticLockConflict
	}

	return nil
}

// findModel は、teacher_permissions を user_id で1件取得します。無ければ nil です。
// users と結合しないため、所属校・有効性を問いません。
func (r *teacherPermissionRepository) findModel(
	ctx context.Context,
	teacherID uint,
) (*TeacherPermissionModel, error) {
	var models []TeacherPermissionModel
	err := gormtx.DBFromContext(ctx, r.db).
		Where("user_id = ?", teacherID).
		Limit(1).
		Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("教員の権限の取得に失敗しました: %w", err)
	}

	if len(models) == 0 {
		return nil, nil
	}

	return &models[0], nil
}
