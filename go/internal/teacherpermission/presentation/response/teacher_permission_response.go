// Package response は teacher-permission Context のレスポンスの型を定義します。
package response

import (
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
)

// invitationStatusPending は、一覧の current_user.invitation_status の固定値です。
const invitationStatusPending = "pending"

// updateMessage は、権限更新の成功時のメッセージです。
const updateMessage = "権限更新に成功しました"

// TeacherPermissionListResponse は、権限一覧のレスポンスです。
type TeacherPermissionListResponse struct {
	CurrentUser CurrentUserResponse                `json:"current_user"`
	Teachers    []TeacherPermissionSummaryResponse `json:"teachers"`
	Meta        MetaResponse                       `json:"meta"`
}

// CurrentUserResponse は、操作者自身の情報です。teacher_permission に版は含めません。
type CurrentUserResponse struct {
	ID                uint                       `json:"id"`
	Name              string                     `json:"name"`
	NameKana          string                     `json:"name_kana"`
	Grade             *GradeResponse             `json:"grade"`
	InvitationStatus  string                     `json:"invitation_status"`
	TeacherPermission *TeacherPermissionResponse `json:"teacher_permission"`
}

// GradeResponse は、学年です。
type GradeResponse struct {
	ID          uint   `json:"id"`
	Year        int    `json:"year"`
	DisplayName string `json:"display_name"`
}

// TeacherPermissionSummaryResponse は、一覧の教員1人分です。
type TeacherPermissionSummaryResponse struct {
	ID                uint                                      `json:"id"`
	Name              string                                    `json:"name"`
	TeacherPermission *TeacherPermissionWithLockVersionResponse `json:"teacher_permission"`
}

// TeacherPermissionDetailResponse は、権限詳細のレスポンスです。
type TeacherPermissionDetailResponse struct {
	ID                uint                                      `json:"id"`
	Name              string                                    `json:"name"`
	TeacherPermission *TeacherPermissionWithLockVersionResponse `json:"teacher_permission"`
}

// TeacherPermissionResponse は、権限の内容です。
type TeacherPermissionResponse struct {
	ID                  uint   `json:"id"`
	GradeScope          string `json:"grade_scope"`
	ManageOtherTeachers bool   `json:"manage_other_teachers"`
}

// TeacherPermissionWithLockVersionResponse は、更新リクエストが送り返す版を含む権限の内容です。
type TeacherPermissionWithLockVersionResponse struct {
	TeacherPermissionResponse
	LockVersion int `json:"lock_version"`
}

// UpdateTeacherPermissionResponse は、権限更新のレスポンスです。
type UpdateTeacherPermissionResponse struct {
	Message string `json:"message"`
}

// MetaResponse は、ページネーションの情報です。
type MetaResponse struct {
	CurrentPage int `json:"current_page"`
	TotalPages  int `json:"total_pages"`
	TotalCount  int `json:"total_count"`
	PerPage     int `json:"per_page"`
}

// NewTeacherPermissionListResponse は、一覧の結果からレスポンスを組み立てます。
func NewTeacherPermissionListResponse(
	result dto.ListTeacherPermissionsResult,
) TeacherPermissionListResponse {
	teachers := make([]TeacherPermissionSummaryResponse, 0, len(result.Permissions))
	for _, p := range result.Permissions {
		teachers = append(teachers, TeacherPermissionSummaryResponse{
			ID: p.TeacherID, Name: p.TeacherName, TeacherPermission: withLockVersion(p.Permission),
		})
	}

	cu := result.CurrentUser

	return TeacherPermissionListResponse{
		CurrentUser: CurrentUserResponse{
			ID: cu.ID, Name: cu.Name, NameKana: cu.NameKana,
			Grade:             newGrade(cu.Grade),
			InvitationStatus:  invitationStatusPending,
			TeacherPermission: withoutLockVersion(cu.Permission),
		},
		Teachers: teachers,
		Meta: MetaResponse{
			CurrentPage: result.CurrentPage, TotalPages: result.TotalPages,
			TotalCount: result.TotalCount, PerPage: result.PerPage,
		},
	}
}

// NewTeacherPermissionDetailResponse は、詳細の結果からレスポンスを組み立てます。
func NewTeacherPermissionDetailResponse(
	result dto.ShowTeacherPermissionResult,
) TeacherPermissionDetailResponse {
	p := result.Permission

	return TeacherPermissionDetailResponse{
		ID: p.TeacherID, Name: p.TeacherName, TeacherPermission: withLockVersion(p.Permission),
	}
}

// NewUpdateTeacherPermissionResponse は、更新成功のレスポンスを返します。
func NewUpdateTeacherPermissionResponse() UpdateTeacherPermissionResponse {
	return UpdateTeacherPermissionResponse{Message: updateMessage}
}

func newGrade(grade *application.GradeSummary) *GradeResponse {
	if grade == nil {
		return nil
	}

	return &GradeResponse{ID: grade.ID, Year: grade.Year, DisplayName: grade.DisplayName}
}

func withoutLockVersion(p *dto.PermissionSummary) *TeacherPermissionResponse {
	if p == nil {
		return nil
	}

	return &TeacherPermissionResponse{
		ID: p.ID, GradeScope: p.GradeScope, ManageOtherTeachers: p.ManageOtherTeachers,
	}
}

func withLockVersion(p *dto.PermissionSummary) *TeacherPermissionWithLockVersionResponse {
	if p == nil {
		return nil
	}

	return &TeacherPermissionWithLockVersionResponse{
		TeacherPermissionResponse: *withoutLockVersion(p), LockVersion: p.LockVersion,
	}
}
