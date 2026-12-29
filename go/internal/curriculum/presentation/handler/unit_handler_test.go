package handler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/curriculum/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

const studentID, ownTaskID uint = 7, 5

// linkedUnit は、studentID の ownTaskID に unit だけが紐づく TaskUnitDirectory です。
type linkedUnit struct {
	unit   uint
	userID uint
}

func (d *linkedUnit) VerifyTaskUnit(_ context.Context, taskID, unitID, userID uint) error {
	d.userID = userID
	if taskID != ownTaskID || userID != studentID {
		return application.ErrTaskNotFound
	}
	if unitID != d.unit {
		return application.ErrUnitNotFound
	}

	return nil
}

// unitFixture は、削除済みのコースと単元1件を持つデータです。
type unitFixture struct {
	router       *gin.Engine
	tasks        *linkedUnit
	tx           *gorm.DB
	course, unit uint
}

// newUnitRouter は、userID が 0 でなければ、その利用者を current user にするルーターを返します。
func newUnitRouter(db *gorm.DB, tasks application.TaskUnitDirectory, userID uint) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.Use(func(c *gin.Context) {
		if userID != 0 {
			ctx := currentuser.WithUser(c.Request.Context(),
				currentuser.User{AccountID: userID, Role: "student"})
			c.Request = c.Request.WithContext(ctx)
		}
	})
	h := handler.NewUnitHandler(application.NewShowUnitDetailService(db, tasks))
	router.GET("/api/v1/student/tasks/:id/units/:unit_id", h.ShowUnitDetail)

	return router
}

func newUnitFixture(t *testing.T) unitFixture {
	t.Helper()

	tx := setupTx(t)
	course := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"level_number": 2, "level_name": "標準", "description": "説明"})
	unit := testdb.Insert(t, tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "方程式"})
	tasks := &linkedUnit{unit: unit}

	return unitFixture{
		router: newUnitRouter(tx, tasks, studentID), tasks: tasks, tx: tx,
		course: course, unit: unit,
	}
}

func unitPath(taskID, unitID any) string {
	return fmt.Sprintf("/api/v1/student/tasks/%v/units/%v", taskID, unitID)
}

// show は、200 の最上位がオブジェクトの本文を返します。
func (f unitFixture) show(t *testing.T) map[string]any {
	t.Helper()

	w := get(f.router, unitPath(ownTaskID, f.unit))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("本文がオブジェクトではありません: %v（%s）", err, w.Body.String())
	}

	return body
}

func requireResponse(t *testing.T, w *httptest.ResponseRecorder, code int, body string) {
	t.Helper()

	if w.Code != code || w.Body.String() != body {
		t.Errorf("status = %d, body = %s, want %d, %s", w.Code, w.Body.String(), code, body)
	}
}

const (
	taskNotFoundBody = `{"errors":["タスクが見つかりません"]}`
	unitNotFoundBody = `{"errors":["単元が見つかりません"]}`
)

func TestShowUnitDetail(t *testing.T) {
	t.Run("正常系", testShowUnit)
	t.Run("単元の項目", testShowUnitKeys)
	t.Run("項目", testShowUnitWithoutTimestamps)
	t.Run("コースの項目", testShowUnitCourseKeys)
	t.Run("利用者", testShowUnitCurrentUser)
	t.Run("task_idが整数でない", testShowUnitInvalidTaskID)
	t.Run("idが整数でない", testShowUnitInvalidUnitID)
	t.Run("タスクが無い", testShowUnitNoTask)
	t.Run("単元が無い", testShowUnitNoUnit)
	t.Run("不整合", testShowUnitInconsistentResponse)
}

func testShowUnit(t *testing.T) {
	f := newUnitFixture(t)

	body := f.show(t)
	course, ok := body["course"].(map[string]any)
	if !ok || body["id"] != float64(f.unit) || body["course_id"] != float64(f.course) ||
		body["unit_name"] != "方程式" || course["id"] != float64(f.course) ||
		course["level_number"] != float64(2) || course["level_name"] != "標準" {
		t.Errorf("body = %v", body)
	}
}

func testShowUnitKeys(t *testing.T) {
	body := newUnitFixture(t).show(t)

	assertKeys(t, body, "id", "course_id", "unit_name", "course")
	if len(body) != 4 {
		t.Errorf("body = %v, want 4項目", body)
	}
}

func testShowUnitWithoutTimestamps(t *testing.T) {
	body := newUnitFixture(t).show(t)

	course, ok := body["course"].(map[string]any)
	if !ok {
		t.Fatalf("course = %v", body["course"])
	}
	for _, key := range []string{"deleted_at", "created_at", "updated_at"} {
		_, inUnit := body[key]
		_, inCourse := course[key]
		if inUnit || inCourse {
			t.Errorf("body = %v, want %s を含まない", body, key)
		}
	}
}

func testShowUnitCourseKeys(t *testing.T) {
	body := newUnitFixture(t).show(t)

	course, ok := body["course"].(map[string]any)
	if !ok || len(course) != 3 {
		t.Fatalf("course = %v, want 3項目", body["course"])
	}
	assertKeys(t, course, "id", "level_number", "level_name")
}

func testShowUnitCurrentUser(t *testing.T) {
	f := newUnitFixture(t)

	f.show(t)
	if f.tasks.userID != studentID {
		t.Errorf("渡した利用者 = %d, want %d", f.tasks.userID, studentID)
	}

	// current user が無ければ、確認を呼ばずに401
	anonymous := &linkedUnit{unit: f.unit}
	w := get(newUnitRouter(f.tx, anonymous, 0), unitPath(ownTaskID, f.unit))
	requireResponse(t, w, http.StatusUnauthorized, `{"errors":["ログインしてください"]}`)
}

func testShowUnitInvalidTaskID(t *testing.T) {
	f := newUnitFixture(t)

	w := get(f.router, unitPath("abc", f.unit))
	requireResponse(t, w, http.StatusNotFound, taskNotFoundBody)
}

func testShowUnitInvalidUnitID(t *testing.T) {
	f := newUnitFixture(t)

	w := get(f.router, unitPath(ownTaskID, "abc"))
	requireResponse(t, w, http.StatusNotFound, unitNotFoundBody)
}

func testShowUnitNoTask(t *testing.T) {
	f := newUnitFixture(t)

	w := get(f.router, unitPath(ownTaskID+1, f.unit))
	requireResponse(t, w, http.StatusNotFound, taskNotFoundBody)
}

func testShowUnitNoUnit(t *testing.T) {
	f := newUnitFixture(t)

	w := get(f.router, unitPath(ownTaskID, f.unit+1))
	requireResponse(t, w, http.StatusNotFound, unitNotFoundBody)
}

func testShowUnitInconsistentResponse(t *testing.T) {
	f := newUnitFixture(t)
	// 紐づきの確認は通るが、単元の行が無い
	f.tasks.unit = 0

	w := get(f.router, unitPath(ownTaskID, 0))
	requireResponse(t, w, http.StatusInternalServerError,
		`{"errors":["internal server error"]}`)
}
