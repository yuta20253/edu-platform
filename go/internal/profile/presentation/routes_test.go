package presentation_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/profile/presentation"
	"github.com/yuta20253/edu-platform/go/internal/profile/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
)

// requireAuth は、Authorization ヘッダーが無ければ401にし、あればログイン済みにするMiddlewareです。
func requireAuth(c *gin.Context) {
	if c.GetHeader("Authorization") == "" {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"errors": []string{"ログインしてください"}})

		return
	}

	user := currentuser.User{AccountID: 1, Role: "student"}
	c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
	c.Next()
}

func newRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	// 依存を持たないHandlerです。本文が空の更新は、検証に失敗して422になり、依存を呼びません
	presentation.RegisterRoutes(router.Group("/api/v1"), requireAuth, handler.NewProfileHandler(
		nil, nil, nil, nil, nil,
	))

	return router
}

func serve(router *gin.Engine, method, path string, authenticated bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	if authenticated {
		req.Header.Set("Authorization", "Bearer token")
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func TestRegisterRoutes_PatchProfile_RequiresAuth(t *testing.T) {
	router := newRouter()

	t.Run("未認証は401", func(t *testing.T) {
		w := serve(router, http.MethodPatch, "/api/v1/profile", false)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", w.Code)
		}
	})

	t.Run("認証済みはHandlerに届く", func(t *testing.T) {
		w := serve(router, http.MethodPatch, "/api/v1/profile", true)

		if w.Code != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422（Handlerの検証）（%s）", w.Code, w.Body.String())
		}
	})

	t.Run("PATCH /api/v1/profile だけが登録される", func(t *testing.T) {
		routes := router.Routes()
		if len(routes) != 1 || routes[0].Method != http.MethodPatch ||
			routes[0].Path != "/api/v1/profile" {
			t.Errorf("Routes() = %v, want PATCH /api/v1/profile のみ", routes)
		}
	})
}
