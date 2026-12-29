package handler_test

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
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/handler"
)

const tasksPath = "/api/v1/student/tasks"

// fakeGoals は、決まった値を返す GoalDirectory です。
type fakeGoals struct {
	owned   bool
	dueDate *time.Time
	err     error
	dueErr  error
	// onCall は、呼び出しのたびに、呼ばれた操作の名前を渡して実行します。
	onCall func(ctx context.Context, method string)
	// calls は、問い合わせた目標と利用者の識別子です。
	calls []goalCall
}

type goalCall struct{ goalID, userID uint }

func (f *fakeGoals) record(ctx context.Context, method string, call goalCall) {
	f.calls = append(f.calls, call)
	if f.onCall != nil {
		f.onCall(ctx, method)
	}
}

func (f *fakeGoals) IsOwnedByUser(
	ctx context.Context, goalID, userID uint,
) (bool, error) {
	f.record(ctx, "IsOwnedByUser", goalCall{goalID: goalID, userID: userID})

	return f.owned, f.err
}

func (f *fakeGoals) FindDueDate(
	ctx context.Context, goalID, userID uint,
) (*time.Time, bool, error) {
	f.record(ctx, "FindDueDate", goalCall{goalID: goalID, userID: userID})

	return f.dueDate, f.owned, f.dueErr
}

// fakeUnits は、呼び出しを記録して、要求された識別子の単元を返す UnitDirectory です。
type fakeUnits struct {
	missing bool
	err     error
	calls   [][]uint
	onCall  func(ctx context.Context, method string)
}

func (f *fakeUnits) ExistsAll(ctx context.Context, _ application.UnitIDSet) (bool, error) {
	if f.onCall != nil {
		f.onCall(ctx, "ExistsAll")
	}

	return !f.missing, f.err
}

func (f *fakeUnits) FindUnitsByIDs(
	ctx context.Context, ids application.UnitIDSet,
) ([]application.UnitRef, error) {
	units, err := f.FindUnitsWithSubjectsByIDs(ctx, ids)
	for i := range units {
		units[i].CourseSubjectName = ""
	}

	return units, err
}

func (f *fakeUnits) FindUnitsWithSubjectsByIDs(
	_ context.Context, ids application.UnitIDSet,
) ([]application.UnitRef, error) {
	f.calls = append(f.calls, ids.Slice())
	if f.err != nil {
		return nil, f.err
	}

	units := make([]application.UnitRef, 0, len(ids))
	for _, id := range ids.Slice() {
		units = append(units, application.UnitRef{
			ID: id, CourseID: 7, UnitName: "単元", CourseLevelNumber: 2,
			CourseLevelName: "標準", CourseSubjectName: "数学",
		})
	}

	return units, nil
}

// fakeStarted は、決まった単元を返す StartedUnitDirectory です。
type fakeStarted struct {
	ids    []uint
	err    error
	onCall func(ctx context.Context, method string)
	// calls は、問い合わせたタスクと利用者の識別子です。
	calls []startedCall
}

type startedCall struct{ taskID, userID uint }

func (f *fakeStarted) FindStartedUnitIDsByTaskID(
	ctx context.Context, taskID, userID uint,
) (application.UnitIDSet, error) {
	f.calls = append(f.calls, startedCall{taskID: taskID, userID: userID})
	if f.onCall != nil {
		f.onCall(ctx, "FindStartedUnitIDsByTaskID")
	}

	return application.NewUnitIDSet(f.ids), f.err
}

type env struct {
	t       *testing.T
	db      *gorm.DB
	router  *gin.Engine
	goals   *fakeGoals
	units   *fakeUnits
	started *fakeStarted
	userID  uint
	goalID  uint
}

func openTaskDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.TaskUnits)

	return db
}

// newHandler は、db を使う Handler を返します。
func (e *env) newHandler(db *gorm.DB) *handler.TaskHandler {
	return handler.NewTaskHandler(
		db, application.NewTaskStore(db), application.NewTaskUnitLinkStore(db),
		application.NewTaskUnitRelationPolicy(), e.goals, e.units, e.started)
}

// newRouter は、operator を current user にして、Handler を登録したルーターを返します。
// operator が 0 の場合は current user を設定しません。
func newRouter(h *handler.TaskHandler, operator *uint) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.Use(func(c *gin.Context) {
		if *operator != 0 {
			user := currentuser.User{AccountID: *operator, Role: "student"}
			c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
		}
	})
	router.GET(tasksPath, h.ListTasks)
	router.GET(tasksPath+"/:id", h.ShowTask)
	router.POST(tasksPath, h.CreateTask)
	router.PATCH(tasksPath+"/:id", h.UpdateTask)

	return router
}

// newEnvOn は、db を使うルーターと、空の依存を持つ環境を返します。利用者と目標は作りません。
func newEnvOn(t *testing.T, db *gorm.DB) *env {
	t.Helper()

	e := &env{
		t: t, db: db,
		goals: &fakeGoals{owned: true}, units: &fakeUnits{}, started: &fakeStarted{},
	}
	e.router = newRouter(e.newHandler(db), &e.userID)

	return e
}

// newEnv は、ロールバックするトランザクションと、ログイン中の生徒とその目標を持つ環境を返します。
func newEnv(t *testing.T) *env {
	t.Helper()

	e := newEnvOn(t, testdb.Begin(t, openTaskDB(t)))
	e.userID = e.student()
	e.goalID = e.goal(e.userID)

	return e
}

func (e *env) student() uint {
	e.t.Helper()

	suffix := testdb.Unique(e.t)

	return testdb.Insert(e.t, e.db, testdb.Users, map[string]any{
		"email": "task" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
}

func (e *env) goal(userID uint) uint {
	e.t.Helper()

	return testdb.Insert(e.t, e.db, testdb.Goals, map[string]any{"user_id": userID, "title": "目標"})
}

// task は、userID のタスクを作ります。values の列は既定値を上書きします。
func (e *env) task(userID uint, values map[string]any) uint {
	e.t.Helper()

	row := map[string]any{
		"user_id": userID, "goal_id": e.goalID, "title": "タスク", "content": "内容",
		"due_date": "2026-12-10",
	}
	for k, v := range values {
		row[k] = v
	}

	return testdb.Insert(e.t, e.db, testdb.Tasks, row)
}

// unit は、単元を1件作ります。taskID が0でなければ、そのタスクに紐づけます。
func (e *env) unit(taskID uint) uint {
	e.t.Helper()

	subject := testdb.Insert(e.t, e.db, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(e.t)})
	course := testdb.Insert(e.t, e.db, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	unit := testdb.Insert(e.t, e.db, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "単元"})
	if taskID != 0 {
		testdb.Insert(e.t, e.db, testdb.TaskUnits,
			map[string]any{"task_id": taskID, "unit_id": unit})
	}

	return unit
}

func (e *env) request(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)

	return w
}

func (e *env) get(path string) *httptest.ResponseRecorder {
	return e.request(http.MethodGet, path, "")
}

func taskPath(id uint) string { return fmt.Sprintf("%s/%d", tasksPath, id) }

func requireResponse(t *testing.T, w *httptest.ResponseRecorder, status int, body string) {
	t.Helper()

	if w.Code != status || w.Body.String() != body {
		t.Errorf("status = %d, body = %s, want %d, %s", w.Code, w.Body.String(), status, body)
	}
}

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()

	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("本文の解析に失敗しました: %v（%d %s）", err, w.Code, w.Body.String())
	}

	return v
}

type listBody struct {
	Tasks []struct {
		ID       uint             `json:"id"`
		Status   string           `json:"status"`
		Priority string           `json:"priority"`
		Units    []map[string]any `json:"units"`
	} `json:"tasks"`
	Meta struct {
		CurrentPage int `json:"current_page"`
		TotalPages  int `json:"total_pages"`
		TotalCount  int `json:"total_count"`
		PerPage     int `json:"per_page"`
	} `json:"meta"`
}

func (e *env) list(query string) listBody {
	e.t.Helper()

	w := e.get(tasksPath + query)
	if w.Code != http.StatusOK {
		e.t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}

	return decode[listBody](e.t, w)
}

func (b listBody) ids() []uint {
	ids := []uint{}
	for _, t := range b.Tasks {
		ids = append(ids, t.ID)
	}

	return ids
}

func TestTaskHandler_ListTasks(t *testing.T) {
	t.Run("tasksとmeta", assertListTasksAndMeta)
	t.Run("per_page未指定", assertListDefaultPerPage)
	t.Run("per_pageの上限", assertListMaxPerPage)
	t.Run("定義外のstatus", assertListUnknownStatus)
	t.Run("文字列で返す", assertListStrings)
	t.Run("startedを含まない", assertListWithoutStarted)
	t.Run("0件", func(t *testing.T) {
		requireResponse(t, newEnv(t).get(tasksPath), http.StatusOK,
			`{"tasks":[],"meta":{"current_page":1,"total_pages":0,"total_count":0,"per_page":5}}`)
	})
	t.Run("0件のtotal_pages", func(t *testing.T) {
		if got := newEnv(t).list("?page=3").Meta; got.TotalPages != 0 || got.CurrentPage != 3 {
			t.Errorf("meta = %+v", got)
		}
	})
	t.Run("未認証", func(t *testing.T) {
		e := newEnv(t)
		e.userID = 0
		for _, path := range []string{tasksPath, taskPath(1)} {
			requireResponse(t, e.get(path), http.StatusUnauthorized,
				`{"errors":["ログインしてください"]}`)
		}
	})
	t.Run("取得の失敗", assertListFails)
}

func assertListTasksAndMeta(t *testing.T) {
	e := newEnv(t)
	first := e.task(e.userID, nil)
	second := e.task(e.userID, nil)
	e.task(e.student(), nil)
	unit := e.unit(first)
	testdb.Insert(t, e.db, testdb.TaskUnits, map[string]any{"task_id": second, "unit_id": unit})

	w := e.get(tasksPath)
	body := decode[map[string]any](t, w)
	if w.Code != http.StatusOK || len(body) != 2 || body["tasks"] == nil || body["meta"] == nil {
		t.Errorf("status = %d, body = %s", w.Code, w.Body.String())
	}
	got := decode[listBody](t, w)
	if !slices.Equal(got.ids(), []uint{first, second}) || got.Meta.TotalCount != 2 ||
		got.Meta.TotalPages != 1 {
		t.Errorf("body = %s", w.Body.String())
	}
	if len(e.units.calls) != 1 || !slices.Equal(e.units.calls[0], []uint{unit}) {
		t.Errorf("単元の取得 = %v, want 1回", e.units.calls)
	}
}

func assertListDefaultPerPage(t *testing.T) {
	e := newEnv(t)
	for range 6 {
		e.task(e.userID, nil)
	}

	for _, query := range []string{"", "?per_page=0", "?per_page=abc"} {
		got := e.list(query)
		if len(got.Tasks) != 5 || got.Meta.PerPage != 5 || got.Meta.TotalPages != 2 {
			t.Errorf("%q: %d件, meta = %+v", query, len(got.Tasks), got.Meta)
		}
	}
	if got := e.list("?page=2"); len(got.Tasks) != 1 || got.Meta.CurrentPage != 2 {
		t.Errorf("2ページ目 = %+v", got)
	}
}

func assertListMaxPerPage(t *testing.T) {
	e := newEnv(t)
	for range 101 {
		e.task(e.userID, nil)
	}

	got := e.list("?per_page=1000")
	if len(got.Tasks) != 100 || got.Meta.PerPage != 100 {
		t.Errorf("%d件, meta = %+v", len(got.Tasks), got.Meta)
	}
}

func assertListUnknownStatus(t *testing.T) {
	e := newEnv(t)
	notStarted := e.task(e.userID, map[string]any{"status": 0})
	inProgress := e.task(e.userID, map[string]any{"status": 1})
	completed := e.task(e.userID, map[string]any{"status": 2})

	for _, query := range []string{"?status=unknown", "?status=2", ""} {
		if got := e.list(query).ids(); !slices.Equal(got, []uint{notStarted, inProgress}) {
			t.Errorf("%q: ids = %v", query, got)
		}
	}
	if got := e.list("?status=completed").ids(); !slices.Equal(got, []uint{completed}) {
		t.Errorf("completed: ids = %v", got)
	}
}

func assertListStrings(t *testing.T) {
	e := newEnv(t)
	e.task(e.userID, map[string]any{"status": 1, "priority": 5})

	got := e.list("")
	if len(got.Tasks) != 1 || got.Tasks[0].Status != "in_progress" ||
		got.Tasks[0].Priority != "very_high" {
		t.Errorf("tasks = %+v", got.Tasks)
	}
}

func assertListWithoutStarted(t *testing.T) {
	e := newEnv(t)
	unit := e.unit(e.task(e.userID, nil))
	e.started.ids = []uint{unit}

	got := e.list("")
	if len(got.Tasks) != 1 || len(got.Tasks[0].Units) != 1 {
		t.Fatalf("tasks = %+v", got.Tasks)
	}
	if _, ok := got.Tasks[0].Units[0]["started"]; ok {
		t.Errorf("unit = %v, want started なし", got.Tasks[0].Units[0])
	}
}

func assertListFails(t *testing.T) {
	e := newEnv(t)
	e.task(e.userID, nil)
	e.units.err = errors.New("単元の失敗")
	if w := e.get(tasksPath); w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}

	closed := testdb.Open(t)
	sqlDB, err := closed.DB()
	if err == nil {
		err = sqlDB.Close()
	}
	if err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}
	failing := newEnvOn(t, closed)
	failing.userID = 1
	for _, path := range []string{tasksPath, taskPath(1)} {
		if w := failing.get(path); w.Code != http.StatusInternalServerError {
			t.Errorf("%s: status = %d, want 500", path, w.Code)
		}
	}
}

func TestTaskHandler_ShowTask(t *testing.T) {
	t.Run("startedを含む", assertShowTaskStarted)
	t.Run("404", func(t *testing.T) {
		e := newEnv(t)
		other := e.task(e.student(), nil)
		deleted := e.task(e.userID, map[string]any{"deleted_at": time.Now().UTC()})

		for _, path := range []string{
			taskPath(other), taskPath(deleted), taskPath(0), tasksPath + "/abc",
		} {
			requireResponse(t, e.get(path), http.StatusNotFound,
				`{"errors":["タスクが見つかりません"]}`)
		}
	})
	t.Run("完了日時は日本時間", func(t *testing.T) {
		e := newEnv(t)
		taskID := e.task(e.userID, map[string]any{
			"status": 2, "completed_at": time.Date(2026, 12, 1, 15, 0, 0, 0, time.UTC),
		})

		body := decode[map[string]any](t, e.get(taskPath(taskID)))
		if body["completed_at"] != "2026/12/02" {
			t.Errorf("completed_at = %v, want 2026/12/02", body["completed_at"])
		}
	})
	t.Run("依存の失敗", func(t *testing.T) {
		e := newEnv(t)
		taskID := e.task(e.userID, nil)
		e.started.err = errors.New("解答の失敗")
		if w := e.get(taskPath(taskID)); w.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", w.Code)
		}
		e.units.err = errors.New("単元の失敗")
		if w := e.get(taskPath(taskID)); w.Code != http.StatusInternalServerError {
			t.Errorf("status = %d, want 500", w.Code)
		}
	})
}

func assertShowTaskStarted(t *testing.T) {
	e := newEnv(t)
	taskID := e.task(e.userID, nil)
	started, notStarted := e.unit(taskID), e.unit(taskID)
	e.started.ids = []uint{started}

	w := e.get(taskPath(taskID))
	body := decode[struct {
		ID    uint `json:"id"`
		Units []struct {
			ID      uint `json:"id"`
			Started bool `json:"started"`
		} `json:"units"`
	}](t, w)
	if w.Code != http.StatusOK || body.ID != taskID || len(body.Units) != 2 {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	for i, want := range []uint{started, notStarted} {
		if body.Units[i].ID != want || body.Units[i].Started != (want == started) {
			t.Errorf("units = %+v", body.Units)
		}
	}
	requireStartedCall(t, e, taskID)
}

// requireStartedCall は、解答の参照が taskID とログイン中の生徒で1回呼ばれたことを確かめます。
func requireStartedCall(t *testing.T, e *env, taskID uint) {
	t.Helper()

	want := []startedCall{{taskID: taskID, userID: e.userID}}
	if !slices.Equal(e.started.calls, want) {
		t.Errorf("解答の参照 = %+v, want %+v", e.started.calls, want)
	}
}

// requireGoalCalls は、目標の参照が want の順に呼ばれたことを確かめます。
func requireGoalCalls(t *testing.T, e *env, want ...goalCall) {
	t.Helper()

	if !slices.Equal(e.goals.calls, want) {
		t.Errorf("目標の参照 = %+v, want %+v", e.goals.calls, want)
	}
}
