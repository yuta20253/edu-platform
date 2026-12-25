// Package handler は teacher-permission Context のHandlerを提供します。
package handler

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/presentation/response"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100

	unauthenticatedMessage = "ログインしてください"
	missingKeyMessage      = "必須パラメータ「teacher_permission」がありません"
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
// page・per_page が不正な場合は、エラーにせず既定値で処理します。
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
		GradeScope:          body.GradeScope,
		ManageOtherTeachers: *body.ManageOtherTeachers,
		LockVersion:         body.LockVersion,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewUpdateTeacherPermissionResponse())
}

// currentUser は、current user を取り出します。無い場合は401にして、ok を偽にします。
// 認証Middlewareが先に未認証を拒否するため、無いのはルートにMiddlewareを付け忘れた場合です。
func currentUser(c *gin.Context) (currentuser.User, bool) {
	user, ok := currentuser.FromContext(c.Request.Context())
	if !ok {
		_ = c.Error(unauthorizedError{})
	}

	return user, ok
}

// teacherIDParam は、パスの id を読みます。1以上の整数でなければ、対象を特定できないため
// 404にして、ok を偽にします。
func teacherIDParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		_ = c.Error(usecase.ErrTargetTeacherNotFound)

		return 0, false
	}

	return uint(id), true
}

// perPage は、per_page を読みます。1以上の整数でなければ既定値、上限を超えれば上限にします。
func perPage(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return defaultPerPage
	}

	return min(n, maxPerPage)
}

// bindBody は、リクエストボディを読み、入力の形式を検証します。
// teacher_permission キーが無い（本文が空を含む）場合は400、形式が不正な場合は422です。
func bindBody(c *gin.Context) (*request.UpdateTeacherPermissionBody, error) {
	var req request.UpdateTeacherPermissionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, missingKeyError{}
		}

		return nil, toValidationError(err)
	}

	if req.TeacherPermission == nil {
		return nil, missingKeyError{}
	}

	return req.TeacherPermission, nil
}

// fieldNames は、検証エラーの Go のフィールド名と、JSONのキーの対応です。
var fieldNames = map[string]string{
	"GradeScope":          "grade_scope",
	"ManageOtherTeachers": "manage_other_teachers",
}

// toValidationError は、バインドの失敗を422のエラーにします。
func toValidationError(err error) error {
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return apperror.NewValidation([]apperror.FieldError{{Message: err.Error()}})
	}

	fields := make([]apperror.FieldError, 0, len(verrs))
	for _, verr := range verrs {
		name, ok := fieldNames[verr.Field()]
		if !ok {
			name = verr.Field()
		}

		fields = append(fields, apperror.FieldError{Field: name, Message: name + "は必須です"})
	}

	return apperror.NewValidation(fields)
}

// missingKeyError は、teacher_permission キーが無いときの400のエラーです。
type missingKeyError struct{}

func (missingKeyError) Error() string { return missingKeyMessage }

func (missingKeyError) StatusCode() int { return http.StatusBadRequest }

func (missingKeyError) LogLevel() slog.Level { return slog.LevelInfo }

// unauthorizedError は、ログインしていないことを表す401のエラーです。
type unauthorizedError struct{}

func (unauthorizedError) Error() string { return unauthenticatedMessage }

func (unauthorizedError) StatusCode() int { return http.StatusUnauthorized }

func (unauthorizedError) LogLevel() slog.Level { return slog.LevelInfo }
