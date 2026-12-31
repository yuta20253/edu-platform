package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

// CurrentUserHandler は、ログイン中のユーザー自身の情報を返すHandlerです。
type CurrentUserHandler struct {
	getCurrentUser *usecase.GetCurrentUserUseCase
}

// NewCurrentUserHandler は CurrentUserHandler を返します。
func NewCurrentUserHandler(getCurrentUser *usecase.GetCurrentUserUseCase) *CurrentUserHandler {
	return &CurrentUserHandler{getCurrentUser: getCurrentUser}
}

// GetCurrentUser は、ログイン中のユーザー自身の情報を返します（GET /api/v1/me）。
//
// 概要:
// 認証Middlewareが先に未認証を拒否するため、current user が無いのは、
// ルートにMiddlewareを付け忘れた場合です。そのときも未認証のまま処理を進めません。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無いか、アカウントが存在しない（退会済みを含む）か、guardian ロール
func (h *CurrentUserHandler) GetCurrentUser(c *gin.Context) {
	user, ok := currentuser.FromContext(c.Request.Context())
	if !ok {
		_ = c.Error(usecase.NewUnauthorizedError(unauthenticatedMsg))

		return
	}

	result, err := h.getCurrentUser.Execute(
		c.Request.Context(), dto.GetCurrentUserQuery{AccountID: user.AccountID},
	)
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewUserEnvelope(result.User))
}
