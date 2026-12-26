package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const internalErrorBody = `{"errors":["internal server error"]}`

// servePanic は、panic するハンドラへのリクエストを処理し、応答とログを返します。
func servePanic(t *testing.T) (*httptest.ResponseRecorder, string) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	var buf bytes.Buffer

	logger := slog.New(slog.NewTextHandler(&buf, nil))

	router := gin.New()
	router.Use(ErrorHandler(logger), Recovery())
	router.GET("/panic", func(*gin.Context) { panic("secret-panic-value") })

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/panic", nil))

	return w, buf.String()
}

func TestRecovery(t *testing.T) {
	t.Run("panicは500の共通の本文になる", func(t *testing.T) {
		w, _ := servePanic(t)

		if w.Code != http.StatusInternalServerError || w.Body.String() != internalErrorBody {
			t.Errorf("status = %d, body = %q, want 500, %s", w.Code, w.Body.String(), internalErrorBody)
		}
	})

	t.Run("panicの値と発生箇所をログに残す", func(t *testing.T) {
		_, log := servePanic(t)

		for _, want := range []string{"level=ERROR", "secret-panic-value", "recovery_test.go"} {
			if !strings.Contains(log, want) {
				t.Errorf("ログに %q がありません: %q", want, log)
			}
		}
	})
}
