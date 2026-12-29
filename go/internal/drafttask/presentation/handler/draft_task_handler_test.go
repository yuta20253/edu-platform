package handler_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

const draftTasksPath = "/api/v1/student/draft_tasks"

type env struct {
	t                    *testing.T
	db                   *gorm.DB
	router               *gin.Engine
	userID, goalID, unit uint
	courseID             uint
}

// newRouter は、operator を current user にして、Handler を登録したルーターを返します。
// operator が 0 の場合は current user を設定しません。
func newRouter(h *handler.DraftTaskHandler, operator *uint) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.Use(func(c *gin.Context) {
		if *operator != 0 {
			user := currentuser.User{AccountID: *operator, Role: "student"}
			c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
		}
	})
	router.GET(draftTasksPath+"/:id", h.ShowDraftTask)

	return router
}

// newHandler は、db と units を使う Handler を返します。
func newHandler(db *gorm.DB, units application.UnitDirectory) *handler.DraftTaskHandler {
	return handler.NewDraftTaskHandler(
		db, application.NewDraftTaskStore(db), application.NewDraftTaskUnitStore(db),
		contextadapter.NewGoalDirectory(goalmanagement.NewContext(db, nil, nil)), units,
	)
}

// newEnv は、ロールバックするトランザクションと、ログイン中の生徒・目標・単元を持つ環境を返します。
func newEnv(t *testing.T) *env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.DraftTaskUnits)
	e := &env{t: t, db: testdb.Begin(t, db)}

	units := contextadapter.NewUnitDirectory(curriculum.NewContext(e.db))
	e.router = newRouter(newHandler(e.db, units), &e.userID)
	e.userID = e.student()
	e.goalID = e.goal(e.userID)
	subject := e.insert(testdb.Subjects, map[string]any{"name": "教科" + testdb.Unique(t)})
	e.courseID = e.insert(testdb.Courses,
		map[string]any{"subject_id": subject, "level_number": 2, "level_name": "標準"})
	e.unit = e.newUnit()

	return e
}

func (e *env) insert(table testdb.Table, values map[string]any) uint {
	e.t.Helper()

	return testdb.Insert(e.t, e.db, table, values)
}

func (e *env) student() uint {
	e.t.Helper()

	suffix := testdb.Unique(e.t)

	return e.insert(testdb.Users, map[string]any{
		"email": "handler" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
}

func (e *env) goal(userID uint) uint {
	e.t.Helper()

	return e.insert(testdb.Goals, map[string]any{"user_id": userID, "title": "目標"})
}

func (e *env) newUnit() uint {
	e.t.Helper()

	return e.insert(testdb.Units, map[string]any{"course_id": e.courseID, "unit_name": "方程式"})
}

// draftTask は、userID の下書きタスクを作り、unitIDs を関連付けます。
func (e *env) draftTask(userID uint, values map[string]any, unitIDs ...uint) uint {
	e.t.Helper()

	row := map[string]any{"user_id": userID, "title": "下書き", "content": "内容"}
	for column, value := range values {
		row[column] = value
	}
	id := e.insert(testdb.DraftTasks, row)
	for _, unitID := range unitIDs {
		e.insert(testdb.DraftTaskUnits, map[string]any{"draft_task_id": id, "unit_id": unitID})
	}

	return id
}

func (e *env) request(method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))

	return w
}

func (e *env) show(id uint) *httptest.ResponseRecorder {
	return e.request(http.MethodGet, fmt.Sprintf("%s/%d", draftTasksPath, id), "")
}

func requireStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()

	if w.Code != want {
		t.Fatalf("status = %d, want %d（%s）", w.Code, want, w.Body.String())
	}
}

func requireBody(t *testing.T, w *httptest.ResponseRecorder, want string) {
	t.Helper()

	if got := w.Body.String(); got != want {
		t.Errorf("本文 = %s\nwant %s", got, want)
	}
}

func requireContains(t *testing.T, w *httptest.ResponseRecorder, parts ...string) {
	t.Helper()

	for _, part := range parts {
		if !strings.Contains(w.Body.String(), part) {
			t.Errorf("本文に %s がありません: %s", part, w.Body.String())
		}
	}
}

// failingUnits は、常に失敗する UnitDirectory です。
type failingUnits struct{}

func (failingUnits) ExistsAll(context.Context, application.UnitIDSet) (bool, error) {
	return false, errors.New("単元を参照できません")
}

func (failingUnits) FindUnitsByIDs(
	context.Context, application.UnitIDSet,
) ([]application.UnitRef, error) {
	return nil, errors.New("単元を参照できません")
}

func TestShowDraftTask(t *testing.T) {
	e := newEnv(t)
	id := e.draftTask(e.userID, map[string]any{
		"goal_id": e.goalID, "priority": 5, "status": 1, "due_date": "2026-12-31",
		"memo": "見せないメモ",
	}, e.unit)
	get := func(t *testing.T, id uint) *httptest.ResponseRecorder {
		t.Helper()

		w := e.show(id)
		requireStatus(t, w, http.StatusOK)

		return w
	}

	t.Run("単元とコース", func(t *testing.T) {
		requireBody(t, get(t, id), fmt.Sprintf(
			`{"id":%d,"user_id":%d,"goal_id":%d,"title":"下書き","content":"内容",`+
				`"due_date":"2026/12/31","priority":"very_high","status":"in_progress",`+
				`"completed_at":null,"units":[{"id":%d,"course_id":%d,"unit_name":"方程式",`+
				`"course":{"id":%d,"level_number":2,"level_name":"標準"}}]}`,
			id, e.userID, e.goalID, e.unit, e.courseID, e.courseID))
	})

	t.Run("メモを含まない", func(t *testing.T) {
		if body := get(t, id).Body.String(); strings.Contains(body, "memo") ||
			strings.Contains(body, "見せないメモ") {
			t.Errorf("本文にメモがあります: %s", body)
		}
	})

	t.Run("単元が無い", func(t *testing.T) {
		requireContains(t, get(t, e.draftTask(e.userID, nil)), `"units":[]`, `"goal_id":null`)
	})

	t.Run("状態と優先度", func(t *testing.T) {
		requireContains(t, get(t, id), `"status":"in_progress"`, `"priority":"very_high"`)
	})

	t.Run("startedを含まない", func(t *testing.T) {
		// "not_started" の値ではなく、キーの有無を確かめる
		if body := get(t, id).Body.String(); strings.Contains(body, `"started":`) {
			t.Errorf("本文に started があります: %s", body)
		}
	})

	t.Run("論理削除済み", func(t *testing.T) {
		deleted := e.draftTask(e.userID, map[string]any{"deleted_at": time.Now().UTC()})
		requireContains(t, get(t, deleted), fmt.Sprintf(`"id":%d,`, deleted))
	})

	t.Run("見つからない", func(t *testing.T) {
		others := e.draftTask(e.student(), nil)
		for _, target := range []uint{others, others + 1000} {
			w := e.show(target)
			requireStatus(t, w, http.StatusNotFound)
			requireBody(t, w, `{"errors":["下書きタスクが見つかりません"]}`)
		}
	})

	t.Run("数値でないid", func(t *testing.T) {
		w := e.request(http.MethodGet, draftTasksPath+"/abc", "")
		requireStatus(t, w, http.StatusNotFound)
		requireBody(t, w, `{"errors":["下書きタスクが見つかりません"]}`)
	})

	t.Run("依存の失敗", func(t *testing.T) {
		router := newRouter(newHandler(e.db, failingUnits{}), &e.userID)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(
			http.MethodGet, fmt.Sprintf("%s/%d", draftTasksPath, id), nil))
		requireStatus(t, w, http.StatusInternalServerError)
	})

	t.Run("未ログイン", func(t *testing.T) {
		nobody := uint(0)
		router := newRouter(newHandler(e.db, failingUnits{}), &nobody)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, draftTasksPath+"/1", nil))
		requireStatus(t, w, http.StatusUnauthorized)
	})
}
