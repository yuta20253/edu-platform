package middleware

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
)

const unauthenticatedBody = `{"errors":["ログインしてください"]}`

// verifyRecorder は、verify の呼び出しを記録して、決めた結果を返します。
type verifyRecorder struct {
	user  currentuser.User
	ok    bool
	err   error
	calls int
	token string
}

func (v *verifyRecorder) verify(_ context.Context, token string) (currentuser.User, bool, error) {
	v.calls++
	v.token = token

	return v.user, v.ok, v.err
}

// authResult は、AuthMiddleware を通したリクエストの結果です。
type authResult struct {
	status        int
	body          string
	handlerCalled bool
	user          currentuser.User
	userFound     bool
}

// serveAuth は、AuthMiddleware の後ろに置いたハンドラへのリクエストを処理します。
// header が空でなければ Authorization ヘッダーに、cookie が空でなければ access_token に設定します。
func serveAuth(t *testing.T, v *verifyRecorder, header, cookie string) authResult {
	t.Helper()
	gin.SetMode(gin.TestMode)

	var res authResult

	router := gin.New()
	router.Use(ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.GET("/protected", AuthMiddleware(v.verify), func(c *gin.Context) {
		res.handlerCalled = true
		res.user, res.userFound = currentuser.FromContext(c.Request.Context())
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if header != "" {
		req.Header.Set("Authorization", header)
	}
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: "access_token", Value: cookie})
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	res.status = w.Code
	res.body = w.Body.String()

	return res
}

var validUser = currentuser.User{AccountID: 5, Role: "student"}

// validVerifier は、validUser を有効として返す verify を返します。
func validVerifier() *verifyRecorder { return &verifyRecorder{user: validUser, ok: true} }

func TestAuthMiddleware(t *testing.T) {
	t.Run("Authorizationヘッダーのトークンをverifyへ渡す", testAuthPassesHeaderToken)
	t.Run("ヘッダーが無ければCookieのトークンを渡す", testAuthPassesCookieToken)
	t.Run("ヘッダーとCookieの両方があればヘッダーが優先", testAuthHeaderOverCookie)
	t.Run("トークンが無いときverifyを呼ばず401", testAuthNoToken)
	t.Run("Bearer以外のAuthorizationはCookieがあっても401", testAuthNonBearer)
	t.Run("verifyがokでないと401でハンドラが呼ばれない", testAuthVerifyNotOK)
	t.Run("verifyがerrorを返すと500になる", testAuthVerifyError)
	t.Run("有効なときハンドラがcurrentuserを読める", testAuthSetsCurrentUser)
}

// Authorizationヘッダーのトークンをverifyへ渡す
func testAuthPassesHeaderToken(t *testing.T) {
	v := validVerifier()

	res := serveAuth(t, v, "Bearer header-token", "")
	if res.status != http.StatusOK || v.calls != 1 || v.token != "header-token" {
		t.Errorf("status = %d, verify %d回 token = %q, want 200, 1回 header-token",
			res.status, v.calls, v.token)
	}
}

// ヘッダーが無ければCookieのトークンを渡す
func testAuthPassesCookieToken(t *testing.T) {
	v := validVerifier()

	res := serveAuth(t, v, "", "cookie-token")
	if res.status != http.StatusOK || v.calls != 1 || v.token != "cookie-token" {
		t.Errorf("status = %d, verify %d回 token = %q, want 200, 1回 cookie-token",
			res.status, v.calls, v.token)
	}
}

// ヘッダーとCookieの両方があればヘッダーが優先
func testAuthHeaderOverCookie(t *testing.T) {
	v := validVerifier()

	res := serveAuth(t, v, "Bearer header-token", "cookie-token")
	if res.status != http.StatusOK || v.calls != 1 || v.token != "header-token" {
		t.Errorf("status = %d, verify %d回 token = %q, want 200, 1回 header-token",
			res.status, v.calls, v.token)
	}
}

// トークンが無いときverifyを呼ばず401
func testAuthNoToken(t *testing.T) {
	v := validVerifier()

	res := serveAuth(t, v, "", "")
	if res.status != http.StatusUnauthorized || res.body != unauthenticatedBody ||
		v.calls != 0 || res.handlerCalled {
		t.Errorf("status = %d, body = %q, verify %d回, handler = %v, want 401, %s, 0回, 呼ばれない",
			res.status, res.body, v.calls, res.handlerCalled, unauthenticatedBody)
	}
}

// Bearer以外のAuthorizationはCookieがあっても401
func testAuthNonBearer(t *testing.T) {
	for _, header := range []string{"Basic abc", "Bearer", "Bearer "} {
		v := validVerifier()

		res := serveAuth(t, v, header, "cookie-token")
		if res.status != http.StatusUnauthorized || v.calls != 0 || res.handlerCalled {
			t.Errorf("Authorization %q: status = %d, verify %d回, handler = %v, want 401, 0回, 呼ばれない",
				header, res.status, v.calls, res.handlerCalled)
		}
	}
}

// verifyがokでないと401でハンドラが呼ばれない
func testAuthVerifyNotOK(t *testing.T) {
	v := &verifyRecorder{ok: false}

	res := serveAuth(t, v, "Bearer token", "")
	if res.status != http.StatusUnauthorized || res.body != unauthenticatedBody ||
		res.handlerCalled || v.calls != 1 {
		t.Errorf("status = %d, body = %q, handler = %v, verify %d回, want 401, %s, 呼ばれない, 1回",
			res.status, res.body, res.handlerCalled, v.calls, unauthenticatedBody)
	}
}

// verifyがerrorを返すと500になる
func testAuthVerifyError(t *testing.T) {
	v := &verifyRecorder{err: errors.New("DB障害")}

	res := serveAuth(t, v, "Bearer token", "")
	if res.status != http.StatusInternalServerError || res.handlerCalled {
		t.Errorf("status = %d, handler = %v, want 500, 呼ばれない", res.status, res.handlerCalled)
	}
}

// 有効なときハンドラがcurrentuserを読める
func testAuthSetsCurrentUser(t *testing.T) {
	v := validVerifier()

	res := serveAuth(t, v, "Bearer token", "")
	if !res.handlerCalled || !res.userFound || res.user != validUser {
		t.Errorf("handler = %v, FromContext = (%+v, %v), want 呼ばれる, (%+v, true)",
			res.handlerCalled, res.user, res.userFound, validUser)
	}
}
