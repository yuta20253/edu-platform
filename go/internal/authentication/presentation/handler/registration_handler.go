package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/response"
)

// RegistrationHandler は、新規登録のHandlerです。
type RegistrationHandler struct {
	register *usecase.RegisterUseCase
}

// NewRegistrationHandler は RegistrationHandler を返します。
func NewRegistrationHandler(register *usecase.RegisterUseCase) *RegistrationHandler {
	return &RegistrationHandler{register: register}
}

// SignUp は、ユーザーを新規登録します（POST /api/v1/student/signup・/teacher/signup・/admin/signup）。
//
// 概要:
// ユーザー情報を最上位のキーで包まずに返します。
// 登録後のロールは、パスではなく本文の user.user_role_name で決まります。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 400: user が無い
//   - 422: 入力の不備か、登録の条件を満たさない
func (h *RegistrationHandler) SignUp(c *gin.Context) {
	var req request.SignUpRequest

	bindErr := c.ShouldBindJSON(&req)
	if err := req.Validate(bindErr); err != nil {
		_ = c.Error(err)

		return
	}

	params := req.User

	result, err := h.register.Execute(c.Request.Context(), dto.RegisterCommand{
		Email:                params.Email,
		Password:             params.Password,
		PasswordConfirmation: params.PasswordConfirmation,
		Name:                 params.Name,
		NameKana:             params.NameKana,
		RoleName:             params.UserRoleName,
		HighSchoolID:         params.HighSchoolID,
		GradeID:              params.GradeID,
		StudentNumber:        params.StudentNumber,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusCreated, response.NewUserResponse(result.User))
}
