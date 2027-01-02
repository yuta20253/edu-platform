package dashboard_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/dashboard"
)

func TestContext_RegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var applied []string
	router := gin.New()
	dashboard.NewContext(slog.New(slog.DiscardHandler), nil, nil).RegisterRoutes(
		router.Group("/api/v1"),
		func(*gin.Context) { applied = append(applied, "auth") },
		func(c *gin.Context) {
			applied = append(applied, "requireStudent")
			c.AbortWithStatus(http.StatusForbidden)
		},
	)

	routes := router.Routes()
	if len(routes) != 1 || routes[0].Method != http.MethodGet ||
		routes[0].Path != "/api/v1/student/dashboard" {
		t.Fatalf("routes = %+v", routes)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, routes[0].Path, nil))

	if w.Code != http.StatusForbidden || !slices.Equal(applied, []string{"auth", "requireStudent"}) {
		t.Errorf("status = %d, applied = %v", w.Code, applied)
	}
}
