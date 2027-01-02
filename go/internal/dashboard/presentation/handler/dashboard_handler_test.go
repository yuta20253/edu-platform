package handler_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/dashboard/application"
	"github.com/yuta20253/edu-platform/go/internal/dashboard/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
)

const dashboardPath = "/api/v1/student/dashboard"

// fakeGoals は、決まった目標を返す GoalSummaryDirectory です。
type fakeGoals struct {
	goals []application.GoalSummary
	err   error
}

func (f fakeGoals) FindUpcomingGoals(
	context.Context, uint, int,
) ([]application.GoalSummary, error) {
	return f.goals, f.err
}

// fakeAnswers は、決まった件数を返す TodayAnswerCountDirectory です。
type fakeAnswers struct {
	count int
	err   error
}

func (f fakeAnswers) FindTodayAnswerCount(context.Context, uint) (int, error) {
	return f.count, f.err
}

func TestDashboardHandler_ShowDashboard(t *testing.T) {
	t.Run("2キーで200", assertTwoKeys)
	t.Run("タスクと単元を返す", assertTasksAndUnits)
	t.Run("目標0件は空配列", assertEmptyGoals)
	t.Run("件数の失敗は0で200", assertCountFailure)
	t.Run("目標の失敗は500", assertGoalsFailure)
	t.Run("パラメータは無視", assertIgnoresParameters)
	t.Run("current userが無ければ401", assertWithoutUser)
}

// get は、user があれば current user にして、target を取得します。
func get(
	t *testing.T, goals fakeGoals, answers fakeAnswers, user *currentuser.User, target string,
) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	logger := slog.New(slog.DiscardHandler)
	h := handler.NewDashboardHandler(application.NewService(goals, answers, logger))
	router := gin.New()
	router.Use(middleware.ErrorHandler(logger))
	router.GET(dashboardPath, func(c *gin.Context) {
		if user != nil {
			c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), *user))
		}
	}, h.ShowDashboard)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))

	return w
}

func student() *currentuser.User {
	return &currentuser.User{AccountID: 7, Role: "student"}
}

func requireResponse(t *testing.T, w *httptest.ResponseRecorder, code int, body string) {
	t.Helper()

	if w.Code != code || w.Body.String() != body {
		t.Errorf("status = %d, body = %s\nwant %d, %s", w.Code, w.Body.String(), code, body)
	}
}

func assertTwoKeys(t *testing.T) {
	text := func(s string) *string { return &s }
	goals := fakeGoals{goals: []application.GoalSummary{{
		ID: 1, Title: "目標", Description: text("説明"), Status: "in_progress",
		DueDate: text("2027/01/05"), Tasks: []application.TaskSummary{},
	}, {ID: 2, Title: "次の目標", Status: "not_started"}}}

	w := get(t, goals, fakeAnswers{count: 3}, student(), dashboardPath)

	// meta は返さない。未設定の項目は null、タスクが無い場合は空配列
	requireResponse(t, w, http.StatusOK,
		`{"goals":[{"id":1,"title":"目標","description":"説明","status":"in_progress",`+
			`"due_date":"2027/01/05","tasks":[]},{"id":2,"title":"次の目標","description":null,`+
			`"status":"not_started","due_date":null,"tasks":[]}],"today_answer_count":3}`)
}

func assertTasksAndUnits(t *testing.T) {
	text := func(s string) *string { return &s }
	goalID := uint(1)
	goals := fakeGoals{goals: []application.GoalSummary{{
		ID: goalID, Title: "目標", Status: "in_progress",
		Tasks: []application.TaskSummary{{
			ID: 3, UserID: 7, GoalID: &goalID, Title: "タスク", Content: "内容",
			DueDate: text("2027/01/04"), Priority: "high", Status: "completed",
			CompletedAt: text("2027/01/03"),
			Units: []application.UnitSummary{{
				ID: 10, CourseID: 20, UnitName: "方程式",
				Course: application.CourseSummary{ID: 20, LevelNumber: 2, LevelName: "標準"},
			}},
		}, {ID: 4, UserID: 7, Title: "空のタスク", Priority: "low", Status: "not_started"}},
	}}}

	w := get(t, goals, fakeAnswers{}, student(), dashboardPath)

	// 単元に started は含めない
	requireResponse(t, w, http.StatusOK,
		`{"goals":[{"id":1,"title":"目標","description":null,"status":"in_progress",`+
			`"due_date":null,"tasks":[{"id":3,"user_id":7,"goal_id":1,"title":"タスク",`+
			`"content":"内容","due_date":"2027/01/04","priority":"high","status":"completed",`+
			`"completed_at":"2027/01/03","units":[{"id":10,"course_id":20,"unit_name":"方程式",`+
			`"course":{"id":20,"level_number":2,"level_name":"標準"}}]},`+
			`{"id":4,"user_id":7,"goal_id":null,"title":"空のタスク","content":"",`+
			`"due_date":null,"priority":"low","status":"not_started","completed_at":null,`+
			`"units":[]}]}],"today_answer_count":0}`)
}

func assertEmptyGoals(t *testing.T) {
	w := get(t, fakeGoals{}, fakeAnswers{count: 2}, student(), dashboardPath)

	requireResponse(t, w, http.StatusOK, `{"goals":[],"today_answer_count":2}`)
}

func assertCountFailure(t *testing.T) {
	answers := fakeAnswers{count: 5, err: errors.New("redisに接続できません")}

	w := get(t, fakeGoals{}, answers, student(), dashboardPath)

	requireResponse(t, w, http.StatusOK, `{"goals":[],"today_answer_count":0}`)
}

func assertGoalsFailure(t *testing.T) {
	goals := fakeGoals{err: errors.New("DBに接続できません")}

	w := get(t, goals, fakeAnswers{}, student(), dashboardPath)

	requireResponse(t, w, http.StatusInternalServerError,
		`{"errors":["internal server error"]}`)
}

func assertIgnoresParameters(t *testing.T) {
	target := dashboardPath + "?page=abc&per_page=-1&user_id=99"

	w := get(t, fakeGoals{}, fakeAnswers{count: 1}, student(), target)

	requireResponse(t, w, http.StatusOK, `{"goals":[],"today_answer_count":1}`)
}

func assertWithoutUser(t *testing.T) {
	w := get(t, fakeGoals{}, fakeAnswers{}, nil, dashboardPath)

	requireResponse(t, w, http.StatusUnauthorized, `{"errors":["ログインしてください"]}`)
}
