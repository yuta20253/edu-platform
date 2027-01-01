package studylog_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/studylog"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// env は、利用者・タスク・単元を持つテスト用のトランザクションです。
type env struct {
	tx                     *gorm.DB
	userID, taskID, unitID uint
}

func newEnv(t *testing.T) env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.StudyLogs, testdb.TaskUnits)
	e := env{tx: testdb.Begin(t, db)}
	suffix := testdb.Unique(t)
	e.userID = testdb.Insert(t, e.tx, testdb.Users, map[string]any{
		"email": "studylogctx" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
	e.taskID = testdb.Insert(t, e.tx, testdb.Tasks,
		map[string]any{"user_id": e.userID, "title": "タスク", "content": "内容"})
	subject := testdb.Insert(t, e.tx, testdb.Subjects, map[string]any{"name": "教科" + suffix})
	course := testdb.Insert(t, e.tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	e.unitID = testdb.Insert(t, e.tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "単元"})

	return e
}

func (e env) log(t *testing.T, startedAt time.Time, minutes int) {
	t.Helper()

	testdb.Insert(t, e.tx, testdb.StudyLogs, map[string]any{
		"user_id": e.userID, "task_id": e.taskID, "unit_id": e.unitID,
		"started_at": startedAt, "duration_minutes": minutes,
	})
}

// studiedAt は、公開操作のテストで使う開始時刻です。日本時間では 11/6 です。
var studiedAt = time.Date(2026, 11, 5, 15, 0, 0, 0, time.UTC)

// studiedDay は、studiedAt の日本時間の暦日です。
var studiedDay = time.Date(2026, 11, 6, 0, 0, 0, 0, time.UTC)

// publicContext は、11/6 に30分の学習ログを持つ Context と env を返します。
func publicContext(t *testing.T) (*studylog.Context, env) {
	t.Helper()

	e := newEnv(t)
	e.log(t, studiedAt, 30)

	return studylog.NewContext(e.tx, nil), e
}

func TestContext_FindStudiedDates(t *testing.T) {
	c, e := publicContext(t)

	got, err := c.FindStudiedDates(t.Context(), e.userID)

	if err != nil || !slices.Equal(got, []time.Time{studiedDay}) {
		t.Errorf("FindStudiedDates() = %v, %v, want %v", got, err, studiedDay)
	}
}

func TestContext_SumStudyMinutesByDate(t *testing.T) {
	c, e := publicContext(t)

	got, err := c.SumStudyMinutesByDate(t.Context(), e.userID, studiedDay, studiedDay)

	want := []studylog.DailyStudyMinutes{{Date: studiedDay, Minutes: 30}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("SumStudyMinutesByDate() = %v, %v, want %v", got, err, want)
	}
}

func TestContext_FindActiveUserIDsAndSumStudyMinutesInPeriod(t *testing.T) {
	c, e := publicContext(t)

	users, total, err := c.FindActiveUserIDsAndSumStudyMinutesInPeriod(
		t.Context(), []uint{e.userID}, studiedDay, studiedDay)

	if err != nil || !slices.Equal(users, []uint{e.userID}) || total != 30 {
		t.Errorf("= %v, %d, %v, want [%d], 30", users, total, err, e.userID)
	}
}

func TestContext_FindActiveUserIDsSince(t *testing.T) {
	c, e := publicContext(t)

	got, err := c.FindActiveUserIDsSince(t.Context(), studiedAt)

	if err != nil || !slices.Contains(got, e.userID) {
		t.Errorf("FindActiveUserIDsSince() = %v, %v, want %d を含む", got, err, e.userID)
	}
}

// 認証のテストで使うトークンです。
const (
	ownerToken   = "owner"
	otherToken   = "other"
	teacherToken = "teacher"
)

// taskStatuses は、task-management の状態を goal-management へ渡す TaskDirectory です。
type taskStatuses struct {
	tasks *taskmanagement.Context
	err   error
}

func (d *taskStatuses) FindTaskStatusesByGoalID(
	ctx context.Context, goalID uint, forUpdate bool,
) (goalmanagement.TaskStatusSet, error) {
	if d.err != nil {
		return nil, d.err
	}

	return d.tasks.FindTaskStatusesByGoalID(ctx, goalID, forUpdate)
}

// server は、実物の Context と Middleware でルートを登録したルーターです。
type server struct {
	env
	goalID, otherID uint
	goalTasks       *taskStatuses
	router          *gin.Engine
}

// newServer は、目標に紐づくタスクを taskStatus の状態で持つ server を返します。
// 目標の状態は未着手です。
func newServer(t *testing.T, taskStatus int) server {
	t.Helper()

	s := server{env: newEnv(t), goalTasks: &taskStatuses{}}
	s.goalID = testdb.Insert(t, s.tx, testdb.Goals,
		map[string]any{"user_id": s.userID, "title": "目標"})
	s.exec(t, "UPDATE tasks SET goal_id = ?, status = ? WHERE id = ?",
		s.goalID, taskStatus, s.taskID)
	testdb.Insert(t, s.tx, testdb.TaskUnits,
		map[string]any{"task_id": s.taskID, "unit_id": s.unitID})
	suffix := testdb.Unique(t)
	s.otherID = testdb.Insert(t, s.tx, testdb.Users, map[string]any{
		"email": "studylogother" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
	goals := goalmanagement.NewContext(s.tx, s.goalTasks, nil)
	s.goalTasks.tasks = taskmanagement.NewContext(s.tx, goals, nil, nil)

	enforcer, err := casbin.NewEnforcer("../../model.conf", "../../configs/casbin_policy.csv")
	if err != nil {
		t.Fatalf("NewEnforcer() error = %v", err)
	}
	users := map[string]currentuser.User{
		ownerToken:   {AccountID: s.userID, Role: "student"},
		otherToken:   {AccountID: s.otherID, Role: "student"},
		teacherToken: {AccountID: s.userID, Role: "teacher"},
	}
	auth := middleware.AuthMiddleware(
		func(_ context.Context, token string) (currentuser.User, bool, error) {
			user, ok := users[token]

			return user, ok, nil
		})
	gin.SetMode(gin.TestMode)
	s.router = gin.New()
	s.router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	studylog.NewContext(s.tx, s.goalTasks.tasks).RegisterRoutes(
		s.router.Group("/api/v1"), auth, middleware.RequireRole(enforcer))

	return s
}

func (s server) exec(t *testing.T, query string, args ...any) {
	t.Helper()

	if err := s.tx.Exec(query, args...).Error; err != nil {
		t.Fatalf("Exec() error = %v", err)
	}
}

func (s server) value(t *testing.T, query string, id uint) int {
	t.Helper()

	var n int
	if err := s.tx.Raw(query, id).Scan(&n).Error; err != nil {
		t.Fatalf("Raw() error = %v", err)
	}

	return n
}

// statuses は、タスクと目標の状態の整数を返します。
func (s server) statuses(t *testing.T) (task, goal int) {
	t.Helper()

	return s.value(t, "SELECT status FROM tasks WHERE id = ?", s.taskID),
		s.value(t, "SELECT status FROM goals WHERE id = ?", s.goalID)
}

func (s server) logCount(t *testing.T) int {
	t.Helper()

	return s.value(t, "SELECT COUNT(*) FROM study_logs WHERE task_id = ?", s.taskID)
}

func (s server) path() string {
	return fmt.Sprintf("/api/v1/student/tasks/%d/units/%d/study_logs", s.taskID, s.unitID)
}

func (s server) request(method, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	return w
}

// start は、学習を開始して、完了操作のパスを返します。
func (s server) start(t *testing.T) string {
	t.Helper()

	w := s.request(http.MethodPost, s.path(), ownerToken)
	var body struct {
		StudyLogID uint `json:"study_log_id"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &body)
	if err != nil || w.Code != http.StatusCreated || body.StudyLogID == 0 {
		t.Fatalf("POST = %d %s, %v", w.Code, w.Body.String(), err)
	}

	return fmt.Sprintf("%s/%d", s.path(), body.StudyLogID)
}

func requireStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()

	if w.Code != want {
		t.Errorf("status = %d（%s）, want %d", w.Code, w.Body.String(), want)
	}
}

func TestStudyLog_Authorization(t *testing.T) {
	s := newServer(t, 0)
	logPath := s.start(t)
	tests := []struct {
		name, token string
		want        int
	}{
		{name: "未認証", token: "", want: http.StatusUnauthorized},
		{name: "student以外", token: teacherToken, want: http.StatusForbidden},
		{name: "他の生徒のタスク", token: otherToken, want: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireStatus(t, s.request(http.MethodPost, s.path(), tt.token), tt.want)
			requireStatus(t, s.request(http.MethodPatch, logPath, tt.token), tt.want)
			if got := s.logCount(t); got != 1 {
				t.Errorf("学習ログ = %d件, want 1", got)
			}
		})
	}

	t.Run("他の生徒の学習ログ", func(t *testing.T) {
		others := testdb.Insert(t, s.tx, testdb.StudyLogs, map[string]any{
			"user_id": s.otherID, "task_id": s.taskID, "unit_id": s.unitID,
			"started_at": studiedAt,
		})

		w := s.request(http.MethodPatch, fmt.Sprintf("%s/%d", s.path(), others), ownerToken)

		requireStatus(t, w, http.StatusNotFound)
	})
}

func TestStudyLog_StartToComplete(t *testing.T) {
	s := newServer(t, 0)

	logPath := s.start(t)
	w := s.request(http.MethodPatch, logPath, ownerToken)

	var body struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil ||
		w.Code != http.StatusOK || body.Status != "completed" {
		t.Fatalf("PATCH = %d %s, %v", w.Code, w.Body.String(), err)
	}
	requireStatus(t, s.request(http.MethodPatch, logPath, ownerToken),
		http.StatusUnprocessableEntity)
}

func TestStudyLog_StatusPropagation(t *testing.T) {
	t.Run("開始で未着手のタスクと目標が進行中になる", func(t *testing.T) {
		s := newServer(t, 0)

		s.start(t)

		if task, goal := s.statuses(t); task != 1 || goal != 1 {
			t.Errorf("task = %d, goal = %d, want 1, 1", task, goal)
		}
	})

	// 目標の状態を未着手のままにして、再評価されないことも確かめる
	for name, status := range map[string]int{"進行中": 1, "完了": 2} {
		t.Run(name+"のタスクは変えない", func(t *testing.T) {
			s := newServer(t, status)

			s.start(t)

			if task, goal := s.statuses(t); task != status || goal != 0 {
				t.Errorf("task = %d, goal = %d, want %d, 0", task, goal, status)
			}
		})
	}

	t.Run("完了ではタスクと目標を変えない", func(t *testing.T) {
		s := newServer(t, 0)
		logPath := s.start(t)
		s.exec(t, "UPDATE tasks SET status = 0 WHERE id = ?", s.taskID)
		s.exec(t, "UPDATE goals SET status = 0 WHERE id = ?", s.goalID)

		requireStatus(t, s.request(http.MethodPatch, logPath, ownerToken), http.StatusOK)

		if task, goal := s.statuses(t); task != 0 || goal != 0 {
			t.Errorf("task = %d, goal = %d, want 0, 0", task, goal)
		}
	})

	t.Run("着手に失敗したら学習ログも残さない", func(t *testing.T) {
		s := newServer(t, 0)
		s.goalTasks.err = errors.New("再評価の失敗")

		w := s.request(http.MethodPost, s.path(), ownerToken)

		requireStatus(t, w, http.StatusInternalServerError)
		if task, goal := s.statuses(t); task != 0 || goal != 0 || s.logCount(t) != 0 {
			t.Errorf("task = %d, goal = %d, logs = %d, want 0", task, goal, s.logCount(t))
		}
	})
}
