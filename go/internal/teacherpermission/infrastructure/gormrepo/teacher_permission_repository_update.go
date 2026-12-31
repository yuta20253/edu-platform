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
//
// 概要:
// 列を Select で明示するのは、structの Updates がゼロ値（own_grade=0・false）を更新しないためです。
// lock_version は optimisticlock.Version が WHERE の条件に加え、成功時に1つ進めます。
// Select で列を絞ると進める式まで除かれるため、lock_version も Select に含めます（値は式で上書きされます）。
// 成功時は、引数の permission.LockVersion も更新後の値に進めます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - permission: 更新する権限。LockVersion が更新条件の版です
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrOptimisticLockConflict: 更新した行が無い（版が現在の値と一致しない）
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

	permission.LockVersion++

	return nil
}
