package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/response"
)

// PasswordResetHandler は、パスワードリセットのHandlerです。
type PasswordResetHandler struct {
	requestReset   *usecase.RequestPasswordResetUseCase
	changePassword *usecase.ChangePasswordUseCase
	verifyToken    *usecase.VerifyResetTokenUseCase
}

// NewPasswordResetHandler は PasswordResetHandler を返します。
func NewPasswordResetHandler(
	requestReset *usecase.RequestPasswordResetUseCase,
	changePassword *usecase.ChangePasswordUseCase,
	verifyToken *usecase.VerifyResetTokenUseCase,
) *PasswordResetHandler {
	return &PasswordResetHandler{
		requestReset: requestReset, changePassword: changePassword, verifyToken: verifyToken,
	}
}

// RequestReset は、パスワード再設定のメールの送信を受け付けます（POST /api/v1/password/reset/request）。
//
// 引数:
//   - c: リクエストのコンテキスト
func (h *PasswordResetHandler) RequestReset(c *gin.Context) {
	var req request.PasswordResetRequestRequest

	// アカウントの有無が分からないよう、読めない本文もエラーにせず、未入力として扱う
	_ = c.ShouldBindJSON(&req)

	result, err := h.requestReset.Execute(c.Request.Context(), dto.RequestPasswordResetCommand{
		Email: req.Email,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.MessageResponse{Message: result.Message})
}

// ChangePassword は、リセットトークンでパスワードを更新します（PATCH /api/v1/password/reset）。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 400: password_reset が無い
//   - 422: 入力の不備、トークンが無効か期限切れ、属性の違反
func (h *PasswordResetHandler) ChangePassword(c *gin.Context) {
	var req request.ChangePasswordRequest

	bindErr := c.ShouldBindJSON(&req)
	if err := req.Validate(bindErr); err != nil {
		_ = c.Error(err)

		return
	}

	params := req.PasswordReset

	result, err := h.changePassword.Execute(c.Request.Context(), dto.ChangePasswordCommand{
		ResetPasswordToken:   params.ResetPasswordToken,
		Password:             params.Password,
		PasswordConfirmation: params.PasswordConfirmation,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.MessageResponse{Message: result.Message})
}

// VerifyResetToken は、リセットトークンが有効かを確認します（POST /api/v1/password/verify）。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: 期限切れ
//   - 404: 該当するアカウントが無い
func (h *PasswordResetHandler) VerifyResetToken(c *gin.Context) {
	var req request.VerifyResetTokenRequest

	// 読めない本文は、トークンの未入力として扱う
	_ = c.ShouldBindJSON(&req)

	result, err := h.verifyToken.Execute(c.Request.Context(), dto.VerifyResetTokenQuery{
		ResetPasswordToken: req.ResetPasswordToken,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.MessageResponse{Message: result.Message})
}
