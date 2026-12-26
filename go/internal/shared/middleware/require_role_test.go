package middleware_test

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
)

// newEnforcer は、リポジトリに含むモデルとポリシーの実物で enforcer を作ります。
func newEnforcer(t *testing.T) *casbin.Enforcer {
	t.Helper()

	enforcer, err := casbin.NewEnforcer("../../../model.conf", "../../../configs/casbin_policy.csv")
	if err != nil {
		t.Fatalf("NewEnforcer() error = %v", err)
	}

	return enforcer
}

// serveWithRole は、role を current user に設定してから RequireRole を通すルーターへ、
// リクエストを送ります。role が空なら current user を設定しません。
// reached は、後段のHandlerまで到達したかです。
func serveWithRole(
	enforcer *casbin.Enforcer,
	role, method, path string,
) (w *httptest.ResponseRecorder, reached bool) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.Use(func(c *gin.Context) {
		if role != "" {
			user := currentuser.User{AccountID: 1, Role: role}
			c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
		}
	})
	router.Use(middleware.RequireRole(enforcer))
	router.Handle(method, path, func(c *gin.Context) {
		reached = true

		c.Status(http.StatusOK)
	})

	w = httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(method, path, nil))

	return w, reached
}

func assertAborted(
	t *testing.T,
	w *httptest.ResponseRecorder,
	reached bool,
	wantStatus int,
	wantBody string,
) {
	t.Helper()

	if reached {
		t.Errorf("後段のHandlerに到達しました")
	}

	if w.Code != wantStatus || w.Body.String() != wantBody {
		t.Errorf("status = %d, body = %q, want %d, %q", w.Code, w.Body.String(), wantStatus, wantBody)
	}
}

func assertEnforceFailure(t *testing.T) {
	// リクエストの定義の項目数が Enforce の引数と合わないモデルは、判定がエラーになる
	m, err := model.NewModelFromString(`
[request_definition]
r = sub, obj
[policy_definition]
p = sub, obj
[policy_effect]
e = some(where (p.eft == allow))
[matchers]
m = r.sub == p.sub && r.obj == p.obj
`)
	if err != nil {
		t.Fatalf("NewModelFromString() error = %v", err)
	}

	enforcer, err := casbin.NewEnforcer(m)
	if err != nil {
		t.Fatalf("NewEnforcer() error = %v", err)
	}

	w, reached := serveWithRole(enforcer, "teacher", http.MethodGet, "/api/v1/teacher/permissions")

	assertAborted(t, w, reached, http.StatusInternalServerError,
		`{"errors":["internal server error"]}`)
}

func TestRequireRole(t *testing.T) {
	const path = "/api/v1/teacher/permissions"

	t.Run("許可されたロールは通る", func(t *testing.T) {
		w, reached := serveWithRole(newEnforcer(t), "teacher", http.MethodGet, path)

		if !reached || w.Code != http.StatusOK {
			t.Errorf("reached = %v, status = %d, want true, 200", reached, w.Code)
		}
	})

	t.Run("ロールが無ければ401", func(t *testing.T) {
		w, reached := serveWithRole(newEnforcer(t), "", http.MethodGet, path)

		assertAborted(t, w, reached, http.StatusUnauthorized, `{"errors":["ログインしてください"]}`)
	})

	t.Run("許可の無いロールは403", func(t *testing.T) {
		const wantBody = `{"errors":["この操作を行う権限がありません"]}`

		for _, role := range []string{"student", "admin"} {
			w, reached := serveWithRole(newEnforcer(t), role, http.MethodGet, path)

			assertAborted(t, w, reached, http.StatusForbidden, wantBody)
		}
	})

	t.Run("判定の失敗は500", assertEnforceFailure)

	t.Run("GETとPATCHがワイルドカードに一致する", func(t *testing.T) {
		for _, tt := range []struct{ method, path string }{
			{http.MethodGet, path},
			{http.MethodGet, path + "/5"},
			{http.MethodPatch, path + "/5"},
		} {
			w, reached := serveWithRole(newEnforcer(t), "teacher", tt.method, tt.path)

			if !reached || w.Code != http.StatusOK {
				t.Errorf("%s %s: reached = %v, status = %d, want true, 200",
					tt.method, tt.path, reached, w.Code)
			}
		}
	})
}
