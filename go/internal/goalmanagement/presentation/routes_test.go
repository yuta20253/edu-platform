package presentation_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/handler"
)

// rejectUnless は、header が無いリクエストを status で打ち切るMiddlewareです。
func rejectUnless(header string, status int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader(header) == "" {
			c.AbortWithStatus(status)
		}
	}
}

func TestRegisterRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	// Middleware で打ち切るため、Handler の依存は使いません
	presentation.RegisterRoutes(router.Group("/api/v1"),
		rejectUnless("X-Auth", http.StatusUnauthorized),
		rejectUnless("X-Student", http.StatusForbidden),
		handler.NewGoalHandler(nil, nil, nil, nil))

	want := []string{
		"DELETE /api/v1/student/goals/:id",
		"GET /api/v1/student/goals",
		"GET /api/v1/student/goals/:id",
		"PATCH /api/v1/student/goals/:id",
		"POST /api/v1/student/goals",
	}
	var got []string
	for _, r := range router.Routes() {
		got = append(got, r.Method+" "+r.Path)
	}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("Routes() = %v, want %v", got, want)
	}

	for _, r := range router.Routes() {
		for header, status := range map[string]int{
			"X-Student": http.StatusUnauthorized, "X-Auth": http.StatusForbidden,
		} {
			req := httptest.NewRequest(r.Method, r.Path, nil)
			req.Header.Set(header, "1")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != status {
				t.Errorf("%s %s（%sだけ）: status = %d, want %d",
					r.Method, r.Path, header, w.Code, status)
			}
		}
	}
}
