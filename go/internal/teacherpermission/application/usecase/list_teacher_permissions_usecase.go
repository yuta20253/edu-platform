package usecase

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/shared/pagination"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
)

// ListTeacherPermissionsUseCase は、同校の教員の権限一覧と、操作者自身の情報を返します。
// 読み取りのみで、トランザクションは使いません。
type ListTeacherPermissionsUseCase struct {
	permissions repository.TeacherPermissionRepository
	users       application.UserDirectory
	grades      application.GradeDirectory
}

// NewListTeacherPermissionsUseCase は ListTeacherPermissionsUseCase を返します。
func NewListTeacherPermissionsUseCase(
	permissions repository.TeacherPermissionRepository,
	users application.UserDirectory,
	grades application.GradeDirectory,
) *ListTeacherPermissionsUseCase {
	return &ListTeacherPermissionsUseCase{permissions: permissions, users: users, grades: grades}
}

// Execute は、操作者と同じ高校の有効な教員の権限を、氏名カナ順で返します。
//
// 概要:
// 該当が0件の場合も、空の一覧を正常に返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - query: 操作者とページの指定
//
// 戻り値:
//   - dto.ListTeacherPermissionsResult: 教員の権限の一覧と操作者自身の情報
//   - error: 失敗の内容
func (u *ListTeacherPermissionsUseCase) Execute(
	ctx context.Context,
	query dto.ListTeacherPermissionsQuery,
) (dto.ListTeacherPermissionsResult, error) {
	result, err := u.list(ctx, query)
	if err != nil {
		return dto.ListTeacherPermissionsResult{}, toAppError(err)
	}

	return result, nil
}

func (u *ListTeacherPermissionsUseCase) list(
	ctx context.Context,
	query dto.ListTeacherPermissionsQuery,
) (dto.ListTeacherPermissionsResult, error) {
	operatorID := query.RequestingTeacher.TeacherID

	operator, schoolID, err := resolveOperator(ctx, u.users, operatorID)
	if err != nil {
		return dto.ListTeacherPermissionsResult{}, err
	}

	page := max(query.Page, 1)

	records, total, err := u.permissions.ListBySchool(ctx, schoolID, page, query.PerPage)
	if err != nil {
		return dto.ListTeacherPermissionsResult{}, err
	}

	summaries := make([]dto.TeacherPermissionSummary, 0, len(records))
	for _, record := range records {
		summaries = append(summaries, toSummary(record))
	}

	currentUser, err := u.currentUser(ctx, operator)
	if err != nil {
		return dto.ListTeacherPermissionsResult{}, err
	}

	meta := pagination.NewMeta(page, query.PerPage, int64(total))

	return dto.ListTeacherPermissionsResult{
		CurrentUser: currentUser,
		Permissions: summaries,
		CurrentPage: meta.CurrentPage,
		TotalPages:  meta.TotalPages,
		TotalCount:  meta.TotalCount,
		PerPage:     meta.PerPage,
	}, nil
}

// currentUser は、操作者自身の氏名・学年・権限を組み立てます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - operator: 操作者の属性
//
// 戻り値:
//   - dto.CurrentUserSummary: 操作者自身の情報
//   - error: 失敗の内容
func (u *ListTeacherPermissionsUseCase) currentUser(
	ctx context.Context,
	operator application.UserAttributes,
) (dto.CurrentUserSummary, error) {
	summary := dto.CurrentUserSummary{
		ID: operator.UserID, Name: operator.Name, NameKana: operator.NameKana,
	}

	ref, err := u.permissions.FindPermissionByTeacherID(ctx, operator.UserID)
	if err != nil {
		return dto.CurrentUserSummary{}, err
	}
	if ref != nil {
		summary.Permission = &dto.PermissionSummary{
			ID:                  ref.ID,
			GradeScope:          ref.GradeScope.String(),
			ManageOtherTeachers: ref.ManageOtherTeachers.CanManage(),
		}
	}

	if operator.GradeID == nil {
		return summary, nil
	}

	grade, found, err := u.grades.FindGradeByID(ctx, *operator.GradeID)
	if err != nil {
		return dto.CurrentUserSummary{}, err
	}
	if found {
		summary.Grade = &grade
	}

	return summary, nil
}
