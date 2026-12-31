// Package handler は authentication Context のHTTP Handlerを定義します。
package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

const (
	accessTokenCookieName = "access_token"
	unauthenticatedMsg    = "ログインしてください"
)

// SessionHandler は、ログイン・ログアウトのHandlerです。
type SessionHandler struct {
	login        *usecase.LoginUseCase
	logout       *usecase.LogoutUseCase
	secureCookie bool
}

// NewSessionHandler は SessionHandler を返します。
// secureCookie が true のとき、アクセストークンの Cookie に Secure を付けます。
func NewSessionHandler(
	login *usecase.LoginUseCase,
	logout *usecase.LogoutUseCase,
	secureCookie bool,
) *SessionHandler {
	return &SessionHandler{login: login, logout: logout, secureCookie: secureCookie}
}

// Login は、メールアドレスとパスワードで認証します（POST /api/v1/user/login）。
//
// 概要:
// アクセストークンを Cookie に設定して、ユーザー情報を返します。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: 認証に失敗した
//   - 422: 入力の不備
func (h *SessionHandler) Login(c *gin.Context) {
	var req request.LoginRequest

	bindErr := c.ShouldBindJSON(&req)
	if err := req.Validate(bindErr); err != nil {
		_ = c.Error(err)

		return
	}

	result, err := h.login.Execute(
		c.Request.Context(), dto.LoginQuery{Email: req.Email, Password: req.Password},
	)
	if err != nil {
		_ = c.Error(err)

		return
	}

	http.SetCookie(c.Writer, h.accessTokenCookie(result.Token, result.ExpiresAt))
	c.JSON(http.StatusOK, response.NewUserEnvelope(result.User))
}

// Logout は、ログイン中のアカウントのセッションを無効にします（DELETE /api/v1/user/logout）。
//
// 概要:
// Cookie を削除します。
// 認証Middlewareが先に未認証を拒否するため、current user が無いのは、
// ルートにMiddlewareを付け忘れた場合です。そのときも未認証のまま処理を進めません。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
func (h *SessionHandler) Logout(c *gin.Context) {
	user, ok := currentuser.FromContext(c.Request.Context())
	if !ok {
		_ = c.Error(usecase.NewUnauthorizedError(unauthenticatedMsg))

		return
	}

	result, err := h.logout.Execute(c.Request.Context(), dto.LogoutCommand{AccountID: user.AccountID})
	if err != nil {
		_ = c.Error(err)

		return
	}

	deleted := h.accessTokenCookie("", time.Unix(0, 0))
	deleted.MaxAge = -1

	http.SetCookie(c.Writer, deleted)
	c.JSON(http.StatusOK, response.MessageResponse{Message: result.Message})
}

// accessTokenCookie は、アクセストークンの Cookie を返します。
//
// 概要:
// Secure は、secureCookie が true のときだけ付けます。
//
// 引数:
//   - value: Cookie の値
//   - expires: 有効期限
//
// 戻り値:
//   - *http.Cookie: Cookie
func (h *SessionHandler) accessTokenCookie(value string, expires time.Time) *http.Cookie {
	return &http.Cookie{
		Name:     accessTokenCookieName,
		Value:    value,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		Secure:   h.secureCookie,
		SameSite: http.SameSiteLaxMode,
	}
}
