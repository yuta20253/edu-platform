package usecase

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

// UpdateTeacherPermissionUseCase は、教員の権限を更新します。
// 教師・管理者のどちらの経路からも呼ばれます。
type UpdateTeacherPermissionUseCase struct {
	permissions repository.TeacherPermissionRepository
	users       application.UserDirectory
	guard       *service.TeacherPermissionUpdateGuard
	tx          transaction.TransactionManager
}

// NewUpdateTeacherPermissionUseCase は UpdateTeacherPermissionUseCase を返します。
func NewUpdateTeacherPermissionUseCase(
	permissions repository.TeacherPermissionRepository,
	users application.UserDirectory,
	guard *service.TeacherPermissionUpdateGuard,
	tx transaction.TransactionManager,
) *UpdateTeacherPermissionUseCase {
	return &UpdateTeacherPermissionUseCase{
		permissions: permissions, users: users, guard: guard, tx: tx,
	}
}

// updateInput は、検証済みの更新後の値です。
type updateInput struct {
	scope       valueobject.GradeScope
	flag        valueobject.ManageOtherTeachersFlag
	lockVersion *int
}

// Execute は、権限を更新します。判定は、対象の特定（404）、操作者の権限（403）、
// lock_version の指定（422）、自己更新・最後の有効教員（422）の順に行い、
// 更新の実行時に版が一致しなければ409にします。
func (u *UpdateTeacherPermissionUseCase) Execute(
	ctx context.Context,
	cmd dto.UpdateTeacherPermissionCommand,
) (dto.UpdateTeacherPermissionResult, error) {
	scope, err := valueobject.NewGradeScope(cmd.GradeScope)
	if err != nil {
		return dto.UpdateTeacherPermissionResult{}, toAppError(err)
	}

	in := updateInput{
		scope: scope, flag: valueobject.NewManageOtherTeachersFlag(cmd.ManageOtherTeachers),
		lockVersion: cmd.LockVersion,
	}

	var result dto.UpdateTeacherPermissionResult

	err = u.tx.WithinTransaction(ctx, func(ctx context.Context) error {
		var updateErr error
		result, updateErr = u.update(ctx, cmd, in)

		return updateErr
	})
	if err != nil {
		return dto.UpdateTeacherPermissionResult{}, toAppError(err)
	}

	return result, nil
}

func (u *UpdateTeacherPermissionUseCase) update(
	ctx context.Context,
	cmd dto.UpdateTeacherPermissionCommand,
	in updateInput,
) (dto.UpdateTeacherPermissionResult, error) {
	schoolID, operator, err := u.resolveScope(ctx, cmd)
	if err != nil {
		return dto.UpdateTeacherPermissionResult{}, err
	}

	record, err := u.permissions.FindByTeacherID(ctx, schoolID, cmd.TeacherID)
	if err != nil {
		return dto.UpdateTeacherPermissionResult{}, err
	}
	if record == nil {
		return dto.UpdateTeacherPermissionResult{}, ErrTargetTeacherNotFound
	}

	if err = u.guard.AuthorizeOperator(operator); err != nil {
		return dto.UpdateTeacherPermissionResult{}, err
	}

	if in.lockVersion == nil {
		return dto.UpdateTeacherPermissionResult{}, ErrLockVersionRequired
	}

	// 権限レコードが無い対象は更新できない
	if record.Permission == nil {
		return dto.UpdateTeacherPermissionResult{}, ErrTargetTeacherNotFound
	}

	if err = u.protect(ctx, cmd, schoolID, operator, record.Permission); err != nil {
		return dto.UpdateTeacherPermissionResult{}, err
	}

	return u.apply(ctx, record, in)
}
