// Package handler は teacher-permission Context のHandlerを提供します。
package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/presentation/response"
)

// TeacherPermissionHandler は、教員の権限の一覧・詳細・更新のHandlerです。
// 業務上の権限判定は行わず、UseCaseの結果とエラーを、レスポンスとミドルウェアへ橋渡しします。
type TeacherPermissionHandler struct {
	list   *usecase.ListTeacherPermissionsUseCase
	show   *usecase.ShowTeacherPermissionUseCase
	update *usecase.UpdateTeacherPermissionUseCase
}

// NewTeacherPermissionHandler は TeacherPermissionHandler を返します。
func NewTeacherPermissionHandler(
	list *usecase.ListTeacherPermissionsUseCase,
	show *usecase.ShowTeacherPermissionUseCase,
	update *usecase.UpdateTeacherPermissionUseCase,
) *TeacherPermissionHandler {
	return &TeacherPermissionHandler{list: list, show: show, update: update}
}

// List は、同校の教員の権限一覧を返します（GET /api/v1/teacher/permissions）。
//
// 概要:
// page・per_page が不正な場合は、エラーにせず既定値で処理します。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
func (h *TeacherPermissionHandler) List(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	page, _ := strconv.Atoi(c.Query("page"))

	result, err := h.list.Execute(c.Request.Context(), dto.ListTeacherPermissionsQuery{
		RequestingTeacher: dto.RequestingTeacher{TeacherID: user.AccountID},
		Page:              page,
		PerPage:           perPage(c.Query("per_page")),
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewTeacherPermissionListResponse(result))
}

// Show は、同校の教員1人の権限詳細を返します（GET /api/v1/teacher/permissions/:id）。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 404: 対象の教員が見つからない（id が1以上の整数でない場合を含む）
func (h *TeacherPermissionHandler) Show(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	teacherID, ok := teacherIDParam(c)
	if !ok {
		return
	}

	result, err := h.show.Execute(c.Request.Context(), dto.ShowTeacherPermissionQuery{
		RequestingTeacher: dto.RequestingTeacher{TeacherID: user.AccountID},
		TeacherID:         teacherID,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewTeacherPermissionDetailResponse(result))
}

// Update は、同校の教員1人の権限を更新します（PATCH /api/v1/teacher/permissions/:id）。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 400: 本文がJSONとして読めない、またはキーが無い
//   - 401: current user が無い
//   - 403: 操作者に他教員を管理する権限が無い
//   - 404: 対象の教員が見つからない（id が1以上の整数でない場合を含む）、
//     または対象に権限レコードが無い
//   - 409: 版が現在の値と一致しない
//   - 422: lock_version の指定や項目の誤り、自己更新、最後の有効な教員の更新
func (h *TeacherPermissionHandler) Update(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	teacherID, ok := teacherIDParam(c)
	if !ok {
		return
	}

	body, err := bindBody(c)
	if err != nil {
		_ = c.Error(err)

		return
	}

	_, err = h.update.Execute(c.Request.Context(), dto.UpdateTeacherPermissionCommand{
		Operator:            dto.Operator{Kind: dto.OperatorKindTeacher, UserID: user.AccountID},
		TeacherID:           teacherID,
		GradeScope:          body.gradeScope,
		ManageOtherTeachers: body.manageOtherTeachers,
		LockVersion:         body.lockVersion,
		RequestError:        body.requestErr,
		FieldError:          body.fieldErr,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewUpdateTeacherPermissionResponse())
}
