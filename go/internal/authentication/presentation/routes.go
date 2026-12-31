// Package presentation は、authentication Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/handler"
)

// Handlers は、ルートに登録するHandlerです。
type Handlers struct {
	Session       *handler.SessionHandler
	CurrentUser   *handler.CurrentUserHandler
	Registration  *handler.RegistrationHandler
	PasswordReset *handler.PasswordResetHandler
}

// RegisterRoutes は、authentication Context の全エンドポイントを登録します。
//
// 概要:
// auth は、ログアウトと現在のユーザーの取得にだけ適用します。
// どちらもロールを問わないため、認可ミドルウェアは適用しません。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証Middleware
//   - h: Handlerの一式
func RegisterRoutes(rg *gin.RouterGroup, auth gin.HandlerFunc, h Handlers) {
	public := rg.Group("")
	{
		public.POST("/user/login", h.Session.Login)
		public.POST("/student/signup", h.Registration.SignUp)
		public.POST("/teacher/signup", h.Registration.SignUp)
		public.POST("/admin/signup", h.Registration.SignUp)
		public.POST("/password/reset/request", h.PasswordReset.RequestReset)
		public.PATCH("/password/reset", h.PasswordReset.ChangePassword)
		public.POST("/password/verify", h.PasswordReset.VerifyResetToken)
	}

	authenticated := rg.Group("")
	authenticated.Use(auth)
	{
		authenticated.DELETE("/user/logout", h.Session.Logout)
		authenticated.GET("/me", h.CurrentUser.GetCurrentUser)
	}
}
