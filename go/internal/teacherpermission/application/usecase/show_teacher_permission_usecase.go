package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
)

// ShowTeacherPermissionUseCase は、同校の教員1人の権限詳細を返します。
// 読み取りのみで、トランザクションは使いません。
type ShowTeacherPermissionUseCase struct {
	permissions repository.TeacherPermissionRepository
	users       application.UserDirectory
}

// NewShowTeacherPermissionUseCase は ShowTeacherPermissionUseCase を返します。
func NewShowTeacherPermissionUseCase(
	permissions repository.TeacherPermissionRepository,
	users application.UserDirectory,
) *ShowTeacherPermissionUseCase {
	return &ShowTeacherPermissionUseCase{permissions: permissions, users: users}
}

// Execute は、同校の query.TeacherID の権限詳細を返します。
// 見つからない（他校・無効化済みを含む）場合は ErrTargetTeacherNotFound です。
// 権限レコードが無い教員は、Permission が nil のまま返します。
func (u *ShowTeacherPermissionUseCase) Execute(
	ctx context.Context,
	query dto.ShowTeacherPermissionQuery,
) (dto.ShowTeacherPermissionResult, error) {
	result, err := u.show(ctx, query)
	if err != nil {
		return dto.ShowTeacherPermissionResult{}, toAppError(err)
	}

	return result, nil
}

func (u *ShowTeacherPermissionUseCase) show(
	ctx context.Context,
	query dto.ShowTeacherPermissionQuery,
) (dto.ShowTeacherPermissionResult, error) {
	_, schoolID, err := resolveOperator(ctx, u.users, query.RequestingTeacher.TeacherID)
	if err != nil {
		return dto.ShowTeacherPermissionResult{}, err
	}

	record, err := u.permissions.FindByTeacherID(ctx, schoolID, query.TeacherID)
	if err != nil {
		return dto.ShowTeacherPermissionResult{}, err
	}
	if record == nil {
		return dto.ShowTeacherPermissionResult{}, ErrTargetTeacherNotFound
	}

	return dto.ShowTeacherPermissionResult{Permission: toSummary(*record)}, nil
}

// resolveOperator は、操作者の属性と所属校を取得します。
// 見つからない、または所属校が未設定の場合は内部エラーです（所属校を前提とする処理ができないため）。
// 一覧・詳細・更新で共通です。
func resolveOperator(
	ctx context.Context,
	users application.UserDirectory,
	userID uint,
) (application.UserAttributes, uint, error) {
	attrs, err := users.GetUserAttributes(ctx, []uint{userID})
	if err != nil {
		return application.UserAttributes{}, 0, err
	}

	if len(attrs) == 0 {
		return application.UserAttributes{}, 0, apperror.NewInternal(
			fmt.Errorf("操作者(id=%d)が見つかりません", userID))
	}

	if attrs[0].HighSchoolID == nil {
		return application.UserAttributes{}, 0, apperror.NewInternal(
			errors.New("操作者の所属校が未設定です"))
	}

	return attrs[0], *attrs[0].HighSchoolID, nil
}

// toSummary は、Repositoryの記録を出力用の TeacherPermissionSummary へ変換します。
func toSummary(record repository.TeacherPermissionRecord) dto.TeacherPermissionSummary {
	summary := dto.TeacherPermissionSummary{
		TeacherID:       record.TeacherID,
		TeacherName:     record.TeacherName,
		TeacherNameKana: record.TeacherNameKana,
	}

	if p := record.Permission; p != nil {
		summary.Permission = &dto.PermissionSummary{
			ID:                  p.ID,
			GradeScope:          p.GradeScope.String(),
			ManageOtherTeachers: p.ManageOtherTeachers.CanManage(),
			LockVersion:         p.LockVersion,
		}
	}

	return summary
}
