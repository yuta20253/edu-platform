package middleware_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
)

const unauthenticatedBody = `{"errors":["ログインしてください"]}`

// verifyRecorder は verify の呼び出しを記録するフェイクです。
type verifyRecorder struct {
	calls int
	token string
	user  currentuser.User
	ok    bool
	err   error
}

func (v *verifyRecorder) verify(
	_ context.Context,
	token string,
) (currentuser.User, bool, error) {
	v.calls++
	v.token = token

	return v.user, v.ok, v.err
}

type authResult struct {
	status        int
	body          string
	handlerCalled bool
	gotUser       currentuser.User
	gotUserOK     bool
}

func runAuth(t *testing.T, v *verifyRecorder, header string, cookie *http.Cookie) authResult {
	t.Helper()
	gin.SetMode(gin.TestMode)

	var res authResult

	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.GET("/protected", middleware.AuthMiddleware(v.verify), func(c *gin.Context) {
		res.handlerCalled = true
		res.gotUser, res.gotUserOK = currentuser.FromContext(c.Request.Context())
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if header != "" {
		req.Header.Set("Authorization", header)
	}

	if cookie != nil {
		req.AddCookie(cookie)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	res.status = w.Code
	res.body = w.Body.String()

	return res
}
