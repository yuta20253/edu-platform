package middleware_test

import (
	"context"
	"errors"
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

type authCase struct {
	name          string
	verify        *verifyRecorder
	header        string
	cookie        *http.Cookie
	wantStatus    int
	wantBody      string
	wantCalls     int
	wantToken     string
	wantHandler   bool
	wantUserFound bool
}

var (
	validUser    = currentuser.User{AccountID: 5, Role: "student"}
	validCookie  = &http.Cookie{Name: "access_token", Value: "cookie-token"}
	internalBody = `{"errors":["internal server error"]}`
)

func authAcceptedCases() []authCase {
	return []authCase{
		{name: "Bearerトークンがverifyへ渡り、後続ハンドラがユーザーを読める",
			verify: &verifyRecorder{user: validUser, ok: true}, header: "Bearer header-token",
			wantStatus: http.StatusOK, wantCalls: 1, wantToken: "header-token",
			wantHandler: true, wantUserFound: true},
		{name: "ヘッダーが無くCookieがあればCookieの値がverifyへ渡る",
			verify: &verifyRecorder{user: validUser, ok: true}, cookie: validCookie,
			wantStatus: http.StatusOK, wantCalls: 1, wantToken: "cookie-token",
			wantHandler: true, wantUserFound: true},
		{name: "ヘッダーとCookieの両方があればヘッダーが優先される",
			verify: &verifyRecorder{user: validUser, ok: true}, header: "Bearer header-token",
			cookie: validCookie, wantStatus: http.StatusOK, wantCalls: 1,
			wantToken: "header-token", wantHandler: true, wantUserFound: true},
	}
}

func authRejectedCases() []authCase {
	return []authCase{
		{name: "AuthorizationがBearer以外ならCookieがあってもトークン無しとして401",
			verify: &verifyRecorder{user: validUser, ok: true}, header: "Basic abc",
			cookie: validCookie, wantStatus: http.StatusUnauthorized, wantBody: unauthenticatedBody},
		{name: "Bearerの後ろが空ならトークン無しとして401",
			verify: &verifyRecorder{user: validUser, ok: true}, header: "Bearer ",
			cookie: validCookie, wantStatus: http.StatusUnauthorized, wantBody: unauthenticatedBody},
		{name: "トークンが無いとverifyを呼ばず401",
			verify:     &verifyRecorder{user: validUser, ok: true},
			wantStatus: http.StatusUnauthorized, wantBody: unauthenticatedBody},
		{name: "verifyがok == falseなら401でハンドラは呼ばれない",
			verify: &verifyRecorder{ok: false}, header: "Bearer header-token",
			wantStatus: http.StatusUnauthorized, wantBody: unauthenticatedBody,
			wantCalls: 1, wantToken: "header-token"},
		{name: "verifyがerrorを返すとErrorHandlerにより500になる",
			verify: &verifyRecorder{err: errors.New("db down")}, header: "Bearer header-token",
			wantStatus: http.StatusInternalServerError, wantBody: internalBody,
			wantCalls: 1, wantToken: "header-token"},
	}
}

func TestAuthMiddleware(t *testing.T) {
	for _, tt := range append(authAcceptedCases(), authRejectedCases()...) {
		t.Run(tt.name, func(t *testing.T) {
			got := runAuth(t, tt.verify, tt.header, tt.cookie)

			if got.status != tt.wantStatus {
				t.Errorf("status = %d, want %d", got.status, tt.wantStatus)
			}

			if tt.wantBody != "" && got.body != tt.wantBody {
				t.Errorf("body = %q, want %q", got.body, tt.wantBody)
			}

			if tt.verify.calls != tt.wantCalls || tt.verify.token != tt.wantToken {
				t.Errorf("verify calls = %d token = %q, want %d / %q",
					tt.verify.calls, tt.verify.token, tt.wantCalls, tt.wantToken)
			}

			if got.handlerCalled != tt.wantHandler {
				t.Errorf("handlerCalled = %v, want %v", got.handlerCalled, tt.wantHandler)
			}

			if got.gotUserOK != tt.wantUserFound || (tt.wantUserFound && got.gotUser != validUser) {
				t.Errorf("FromContext = (%+v, %v), want (%+v, %v)",
					got.gotUser, got.gotUserOK, validUser, tt.wantUserFound)
			}
		})
	}
}
