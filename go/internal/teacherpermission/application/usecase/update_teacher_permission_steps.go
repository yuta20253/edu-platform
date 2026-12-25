package usecase

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/service"
)

// resolveScope は、更新対象を探す所属校と、ガードに渡す操作者を決めます。
// 教師は自身の所属校で、管理者は対象教員自身の所属校で探します。
func (u *UpdateTeacherPermissionUseCase) resolveScope(
	ctx context.Context,
	cmd dto.UpdateTeacherPermissionCommand,
) (uint, service.Operator, error) {
	if cmd.Operator.Kind == dto.OperatorKindAdmin {
		schoolID, err := u.targetSchool(ctx, cmd.TeacherID)

		return schoolID, service.Operator{Kind: service.OperatorKindAdmin}, err
	}

	_, schoolID, err := resolveOperator(ctx, u.users, cmd.Operator.UserID)
	if err != nil {
		return 0, service.Operator{}, err
	}

	own, err := u.permissions.FindByTeacherID(ctx, schoolID, cmd.Operator.UserID)
	if err != nil {
		return 0, service.Operator{}, err
	}

	operator := service.Operator{Kind: service.OperatorKindTeacher}
	if own != nil {
		operator.Permission = own.Permission
	}

	return schoolID, operator, nil
}

// targetSchool は、管理者の更新で、対象教員の所属校を返します。
// 対象が見つからない・教員でない・無効化済み・所属校が無い場合は ErrTargetTeacherNotFound です。
func (u *UpdateTeacherPermissionUseCase) targetSchool(
	ctx context.Context,
	teacherID uint,
) (uint, error) {
	attrs, err := u.users.GetUserAttributes(ctx, []uint{teacherID})
	if err != nil {
		return 0, err
	}

	if len(attrs) == 0 || attrs[0].Role != "teacher" || attrs[0].Deactivated ||
		attrs[0].HighSchoolID == nil {
		return 0, ErrTargetTeacherNotFound
	}

	return *attrs[0].HighSchoolID, nil
}

// protect は、自己更新・最後の有効教員を判定します。管理者は判定しません。
// 対象に権限レコードが無い場合は、保護の対象にならない（操作者本人でも、最後の教員でもない）ため、
// 呼び出し側が ErrTargetTeacherNotFound にします。
func (u *UpdateTeacherPermissionUseCase) protect(
	ctx context.Context,
	cmd dto.UpdateTeacherPermissionCommand,
	schoolID uint,
	operator service.Operator,
	target *entity.TeacherPermission,
) error {
	if target == nil {
		return ErrTargetTeacherNotFound
	}

	hasOther := false

	if cmd.Operator.Kind != dto.OperatorKindAdmin {
		count, err := u.users.CountActiveTeachers(ctx, schoolID, cmd.TeacherID)
		if err != nil {
			return err
		}

		hasOther = count > 0
	}

	return u.guard.ProtectTarget(operator, target, hasOther)
}

// apply は、入力の版を更新条件として、権限を更新します。
// 取得した版ではなく、リクエストが送ってきた版を使うため、古い版は競合として検出されます。
// 成功後の permission.LockVersion は、Repository が更新後の値にします。
func (u *UpdateTeacherPermissionUseCase) apply(
	ctx context.Context,
	record *repository.TeacherPermissionRecord,
	in updateInput,
) (dto.UpdateTeacherPermissionResult, error) {
	permission := record.Permission
	permission.LockVersion = *in.lockVersion
	permission.UpdateGradeScope(in.scope)
	permission.UpdateManageOtherTeachers(in.flag)

	if err := u.permissions.Update(ctx, permission); err != nil {
		return dto.UpdateTeacherPermissionResult{}, err
	}

	return dto.UpdateTeacherPermissionResult{Permission: toSummary(*record)}, nil
}
