package usecase

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// UserDetailAssembler は、ログイン・登録・GET /api/v1/me が返すユーザー情報一式を合成します。
// 読み取りのみで、トランザクションは使いません。
type UserDetailAssembler struct {
	highSchools        application.HighSchoolDirectory
	grades             application.GradeDirectory
	profiles           application.ProfileReader
	teacherPermissions application.TeacherPermissionReader
}

// NewUserDetailAssembler は UserDetailAssembler を返します。
func NewUserDetailAssembler(
	highSchools application.HighSchoolDirectory,
	grades application.GradeDirectory,
	profiles application.ProfileReader,
	teacherPermissions application.TeacherPermissionReader,
) *UserDetailAssembler {
	return &UserDetailAssembler{
		highSchools:        highSchools,
		grades:             grades,
		profiles:           profiles,
		teacherPermissions: teacherPermissions,
	}
}

// Assemble は、account と roleName からユーザー情報一式を組み立てます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - account: 対象のアカウント
//   - roleName: ロール名
//
// 戻り値:
//   - dto.UserDetail: ユーザー情報一式
//   - error: 失敗の内容
func (a *UserDetailAssembler) Assemble(
	ctx context.Context,
	account *entity.Account,
	roleName string,
) (dto.UserDetail, error) {
	detail := dto.UserDetail{
		AccountID: account.ID,
		Email:     account.Email.String(),
		RoleID:    account.UserRoleID,
		RoleName:  roleName,
	}

	if err := a.assembleSchool(ctx, account, &detail); err != nil {
		return dto.UserDetail{}, err
	}

	profile, err := a.profiles.FindProfileSummary(ctx, account.ID)
	if err != nil {
		return dto.UserDetail{}, fmt.Errorf("プロフィールの取得に失敗しました: %w", err)
	}

	detail.Profile = profile

	if roleName == valueobject.RoleNameTeacher {
		detail.TeacherPermission, err = a.teacherPermissions.FindTeacherPermission(ctx, account.ID)
		if err != nil {
			return dto.UserDetail{}, fmt.Errorf("教員の権限設定の取得に失敗しました: %w", err)
		}
	}

	if roleName == valueobject.RoleNameStudent {
		linked := account.StudentNumber != nil
		detail.AccountLinked = &linked
	}

	return detail, nil
}

// assembleSchool は、高校・学年を detail に設定します。
//
// 概要:
// 設定されている場合のみ、それぞれのDirectoryから取得します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - account: 対象のアカウント
//   - detail: 設定先
//
// 戻り値:
//   - error: 失敗の内容
func (a *UserDetailAssembler) assembleSchool(
	ctx context.Context,
	account *entity.Account,
	detail *dto.UserDetail,
) error {
	if account.HighSchoolID != nil {
		highSchool, found, err := a.highSchools.FindHighSchoolByID(ctx, *account.HighSchoolID)
		if err != nil {
			return fmt.Errorf("高校の取得に失敗しました: %w", err)
		}
		if found {
			detail.HighSchool = &highSchool
		}
	}

	if account.GradeID != nil {
		grade, found, err := a.grades.FindGradeByID(ctx, *account.GradeID)
		if err != nil {
			return fmt.Errorf("学年の取得に失敗しました: %w", err)
		}
		if found {
			detail.Grade = &grade
		}
	}

	return nil
}
