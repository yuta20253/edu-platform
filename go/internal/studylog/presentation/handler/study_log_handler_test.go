package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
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
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
	"github.com/yuta20253/edu-platform/go/internal/studylog/presentation/handler"
)

const (
	taskNotFoundBody     = `{"errors":["タスクが見つかりません"]}`
	unitNotFoundBody     = `{"errors":["単元が見つかりません"]}`
	studyLogNotFoundBody = `{"errors":["学習記録が見つかりません"]}`
	completedBody        = `{"errors":["この学習ログはすでに完了しています"]}`
)

// fakeTasks は、1組のタスクと単元だけを持つ TaskUnitDirectory と TaskStarter です。
type fakeTasks struct {
	taskID, unitID, userID uint
	verifyErr, startErr    error
	started                []uint
	// conn は、トランザクション外の接続です。指定すると、着手がトランザクション内かを startedInTx に残します。
	conn        *gorm.DB
	startedInTx bool
}

func (f *fakeTasks) VerifyTaskUnit(_ context.Context, taskID, unitID, userID uint) error {
	switch {
	case f.verifyErr != nil:
		return f.verifyErr
	case taskID != f.taskID || userID != f.userID:
		return application.ErrTaskNotFound
	case unitID != f.unitID:
		return application.ErrUnitNotFound
	}

	return nil
}

func (f *fakeTasks) StartTask(ctx context.Context, taskID uint) error {
	f.started = append(f.started, taskID)
	if f.conn != nil {
		_, f.startedInTx = gormtx.DBFromContext(ctx, f.conn).Statement.ConnPool.(gorm.TxCommitter)
	}

	return f.startErr
}

// env は、Handler を実 DB の Store とテスト用の参照で組み立てたものです。
type env struct {
	tx     *gorm.DB
	tasks  *fakeTasks
	router *gin.Engine
	// anonymous は、current user の無いルーターです。
	anonymous *gin.Engine
}

func newEnv(t *testing.T) env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.StudyLogs)
	e := env{tx: testdb.Begin(t, db)}
	suffix := testdb.Unique(t)
	userID := testdb.Insert(t, e.tx, testdb.Users, map[string]any{
		"email": "studyloghandler" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
	taskID := testdb.Insert(t, e.tx, testdb.Tasks,
		map[string]any{"user_id": userID, "title": "タスク", "content": "内容"})
	subject := testdb.Insert(t, e.tx, testdb.Subjects, map[string]any{"name": "教科" + suffix})
	course := testdb.Insert(t, e.tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	unitID := testdb.Insert(t, e.tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "単元"})
	e.tasks = &fakeTasks{taskID: taskID, unitID: unitID, userID: userID}

	h := handler.NewStudyLogHandler(
		e.tx, application.NewStudyLogStore(e.tx), e.tasks, e.tasks)
	e.router = newRouter(h, e.authenticate())
	e.anonymous = newRouter(h, func(*gin.Context) {})

	return e
}

// authenticate は、操作者を current user にするミドルウェアを返します。
func (e env) authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(),
			currentuser.User{AccountID: e.tasks.userID, Role: "student"}))
	}
}

func newRouter(h *handler.StudyLogHandler, auth gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))), auth)
	router.POST("/tasks/:id/units/:unit_id/study_logs", h.CreateStudyLog)
	router.PATCH("/tasks/:id/units/:unit_id/study_logs/:study_log_id", h.CompleteStudyLog)

	return router
}

func (e env) path() string {
	return fmt.Sprintf("/tasks/%d/units/%d/study_logs", e.tasks.taskID, e.tasks.unitID)
}

func (e env) logPath(id uint) string {
	return fmt.Sprintf("%s/%d", e.path(), id)
}

func request(router *gin.Engine, method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(method, path, nil))

	return w
}

func requireResponse(t *testing.T, w *httptest.ResponseRecorder, status int, body string) {
	t.Helper()

	if w.Code != status || strings.TrimSpace(w.Body.String()) != body {
		t.Errorf("response = %d %s, want %d %s", w.Code, w.Body.String(), status, body)
	}
}

// log は、操作者の学習ログを1件作ります。extra は列の値を上書きします。
func (e env) log(t *testing.T, startedAt time.Time, extra map[string]any) uint {
	t.Helper()

	values := map[string]any{
		"user_id": e.tasks.userID, "task_id": e.tasks.taskID, "unit_id": e.tasks.unitID,
		"started_at": startedAt,
	}
	maps.Copy(values, extra)

	return testdb.Insert(t, e.tx, testdb.StudyLogs, values)
}

// logs は、操作者の学習ログを作成順に読みます。
func (e env) logs(t *testing.T) []application.StudyLog {
	t.Helper()

	var logs []application.StudyLog
	err := e.tx.Raw("SELECT * FROM study_logs WHERE user_id = ? ORDER BY id", e.tasks.userID).
		Scan(&logs).Error
	if err != nil {
		t.Fatalf("学習ログの読み取りに失敗しました: %v", err)
	}

	return logs
}

// createdID は、作成のレスポンスから学習ログの識別子を読みます。
func createdID(t *testing.T, w *httptest.ResponseRecorder) uint {
	t.Helper()

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d（%s）, want 201", w.Code, w.Body.String())
	}
	var body map[string]uint
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body) != 1 {
		t.Fatalf("body = %s, %v", w.Body.String(), err)
	}

	return body["study_log_id"]
}

func TestStudyLogHandler_CreateStudyLog(t *testing.T) {
	t.Run("学習中で作成して着手する", func(t *testing.T) {
		e := newEnv(t)
		before := time.Now().Add(-time.Second)

		id := createdID(t, request(e.router, http.MethodPost, e.path()))

		logs := e.logs(t)
		if len(logs) != 1 || logs[0].ID != id || logs[0].TaskID != e.tasks.taskID ||
			logs[0].UnitID != e.tasks.unitID {
			t.Fatalf("logs = %+v, id = %d", logs, id)
		}
		if logs[0].Status != application.StudyLogStatusStudying || logs[0].EndedAt != nil ||
			logs[0].StartedAt.Before(before) || logs[0].StartedAt.After(time.Now()) {
			t.Errorf("log = %+v", logs[0])
		}
		if !slices.Equal(e.tasks.started, []uint{e.tasks.taskID}) {
			t.Errorf("着手したタスク = %v, want [%d]", e.tasks.started, e.tasks.taskID)
		}
	})

	t.Run("学習中のログがあっても作成する", func(t *testing.T) {
		e := newEnv(t)

		first := createdID(t, request(e.router, http.MethodPost, e.path()))
		second := createdID(t, request(e.router, http.MethodPost, e.path()))

		if first == second || len(e.logs(t)) != 2 {
			t.Errorf("id = %d, %d, logs = %d件", first, second, len(e.logs(t)))
		}
	})

	t.Run("対象の確認に失敗したら作成しない", assertCreateRejected)
	t.Run("current userが無い", func(t *testing.T) {
		e := newEnv(t)

		w := request(e.anonymous, http.MethodPost, e.path())

		requireResponse(t, w, http.StatusUnauthorized, `{"errors":["ログインしてください"]}`)
	})
}

func assertCreateRejected(t *testing.T) {
	failures := []struct {
		name   string
		err    error
		status int
		body   string
	}{
		{"他の生徒のタスク", application.ErrTaskNotFound, http.StatusNotFound, taskNotFoundBody},
		{"紐づかない単元", application.ErrUnitNotFound, http.StatusNotFound, unitNotFoundBody},
		{"確認の失敗", errors.New("接続の失敗"), http.StatusInternalServerError,
			`{"errors":["internal server error"]}`},
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			e.tasks.verifyErr = tt.err

			w := request(e.router, http.MethodPost, e.path())

			requireResponse(t, w, tt.status, tt.body)
			if len(e.logs(t)) != 0 || len(e.tasks.started) != 0 {
				t.Error("学習ログの作成か着手が行われています")
			}
		})
	}
}

func TestStudyLogHandler_CreateStudyLog_Rollback(t *testing.T) {
	e := newEnv(t)
	e.tasks.startErr = errors.New("着手の失敗")

	w := request(e.router, http.MethodPost, e.path())

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
	if logs := e.logs(t); len(logs) != 0 {
		t.Errorf("学習ログが残っています: %+v", logs)
	}
}

func TestStudyLogHandler_CreateStudyLog_SameTransaction(t *testing.T) {
	e := newEnv(t)
	// Store と着手にはトランザクション外の接続を渡し、ctx のトランザクションを使うことを確かめる
	conn := testdb.Open(t)
	err := conn.Callback().Create().Before("gorm:begin_transaction").Register(
		"test:require_tx", func(tx *gorm.DB) {
			if _, ok := tx.Statement.ConnPool.(gorm.TxCommitter); !ok {
				_ = tx.AddError(errors.New("トランザクションの外で作成しています"))
			}
		})
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	e.tasks.conn = conn
	router := newRouter(handler.NewStudyLogHandler(
		e.tx, application.NewStudyLogStore(conn), e.tasks, e.tasks), e.authenticate())

	createdID(t, request(router, http.MethodPost, e.path()))

	if !e.tasks.startedInTx {
		t.Error("トランザクションの外で着手しています")
	}
}

func TestStudyLogHandler_StoresUTC(t *testing.T) {
	e := newEnv(t)
	var startedAt, endedAt *time.Location
	// コールバックはこのテストが開いた接続だけに登録される
	err := errors.Join(
		e.tx.Callback().Create().Before("gorm:create").Register("test:started_at",
			func(tx *gorm.DB) {
				if log, ok := tx.Statement.Dest.(*application.StudyLog); ok {
					startedAt = log.StartedAt.Location()
				}
			}),
		e.tx.Callback().Update().Before("gorm:update").Register("test:ended_at",
			func(tx *gorm.DB) {
				if log, ok := tx.Statement.Dest.(*application.StudyLog); ok {
					endedAt = log.EndedAt.Location()
				}
			}),
	)
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	id := createdID(t, request(e.router, http.MethodPost, e.path()))
	if w := request(e.router, http.MethodPatch, e.logPath(id)); w.Code != http.StatusOK {
		t.Fatalf("PATCH = %d %s", w.Code, w.Body.String())
	}

	if startedAt != time.UTC || endedAt != time.UTC {
		t.Errorf("保存する時刻のロケーション = %v, %v, want UTC", startedAt, endedAt)
	}
}

func TestStudyLogHandler_CompleteStudyLog(t *testing.T) {
	t.Run("完了にして5項目を返す", assertCompletes)
	t.Run("日時は日本時間の小数3桁", assertTimeFormat)
	t.Run("見つからない学習ログは404", assertMissingLog)
	t.Run("完了済みは422", assertAlreadyCompleted)
	t.Run("確認の失敗と未認証", func(t *testing.T) {
		e := newEnv(t)
		id := e.log(t, time.Now(), nil)

		requireResponse(t, request(e.anonymous, http.MethodPatch, e.logPath(id)),
			http.StatusUnauthorized, `{"errors":["ログインしてください"]}`)
		e.tasks.verifyErr = application.ErrTaskNotFound
		requireResponse(t, request(e.router, http.MethodPatch, e.logPath(id)),
			http.StatusNotFound, taskNotFoundBody)
		if e.logs(t)[0].Status != application.StudyLogStatusStudying {
			t.Error("学習ログが完了になっています")
		}
	})
}

func assertCompletes(t *testing.T) {
	e := newEnv(t)
	id := e.log(t, time.Now().Add(-10*time.Minute-30*time.Second), nil)

	w := request(e.router, http.MethodPatch, e.logPath(id))

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Code != http.StatusOK {
		t.Fatalf("response = %d %s, %v", w.Code, w.Body.String(), err)
	}
	want := []string{"duration_minutes", "ended_at", "id", "started_at", "status"}
	if got := slices.Sorted(maps.Keys(body)); !slices.Equal(got, want) {
		t.Errorf("項目 = %v, want %v", got, want)
	}
	if body["id"] != float64(id) || body["status"] != "completed" ||
		body["duration_minutes"] != float64(10) {
		t.Errorf("body = %v", body)
	}
	got := e.logs(t)[0]
	if got.Status != application.StudyLogStatusCompleted || got.EndedAt == nil ||
		got.DurationMinutes == nil || *got.DurationMinutes != 10 {
		t.Errorf("保存した値 = %+v", got)
	}
	if len(e.tasks.started) != 0 {
		t.Errorf("着手が呼ばれています: %v", e.tasks.started)
	}
}

func assertTimeFormat(t *testing.T) {
	e := newEnv(t)
	id := e.log(t, time.Date(2026, 11, 6, 12, 34, 56, 789012000, time.UTC), nil)

	w := request(e.router, http.MethodPatch, e.logPath(id))

	var body struct {
		StartedAt string `json:"started_at"`
		EndedAt   string `json:"ended_at"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Unmarshal() error = %v（%s）", err, w.Body.String())
	}
	if want := "2026-11-06T21:34:56.789+09:00"; body.StartedAt != want {
		t.Errorf("started_at = %q, want %q", body.StartedAt, want)
	}
	ended, err := time.Parse("2006-01-02T15:04:05.000-07:00", body.EndedAt)
	if err != nil || !strings.HasSuffix(body.EndedAt, "+09:00") ||
		time.Since(ended).Abs() > time.Minute {
		t.Errorf("ended_at = %q, %v", body.EndedAt, err)
	}
}

func assertMissingLog(t *testing.T) {
	e := newEnv(t)
	suffix := testdb.Unique(t)
	other := testdb.Insert(t, e.tx, testdb.Users, map[string]any{
		"email": "studylogother" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
	others := e.log(t, time.Now(), map[string]any{"user_id": other})

	for _, id := range []uint{0, others} {
		w := request(e.router, http.MethodPatch, e.logPath(id))

		requireResponse(t, w, http.StatusNotFound, studyLogNotFoundBody)
	}
}

func assertAlreadyCompleted(t *testing.T) {
	e := newEnv(t)
	endedAt := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	id := e.log(t, endedAt.Add(-time.Minute), map[string]any{
		"status": 1, "ended_at": endedAt, "duration_minutes": 1,
	})

	w := request(e.router, http.MethodPatch, e.logPath(id))

	requireResponse(t, w, http.StatusUnprocessableEntity, completedBody)
	if got := e.logs(t)[0]; !got.EndedAt.Equal(endedAt) || *got.DurationMinutes != 1 {
		t.Errorf("保存した値が変わりました: %+v", got)
	}
}

func TestStudyLogHandler_InvalidID(t *testing.T) {
	e := newEnv(t)
	task, unit := e.tasks.taskID, e.tasks.unitID
	tests := []struct {
		name, method, path, body string
	}{
		{"作成のタスク", http.MethodPost,
			fmt.Sprintf("/tasks/abc/units/%d/study_logs", unit), taskNotFoundBody},
		{"作成の単元", http.MethodPost,
			fmt.Sprintf("/tasks/%d/units/abc/study_logs", task), unitNotFoundBody},
		{"完了のタスク", http.MethodPatch,
			fmt.Sprintf("/tasks/abc/units/%d/study_logs/1", unit), taskNotFoundBody},
		{"完了の単元", http.MethodPatch,
			fmt.Sprintf("/tasks/%d/units/abc/study_logs/1", task), unitNotFoundBody},
		{"完了の学習ログ", http.MethodPatch, e.path() + "/abc", studyLogNotFoundBody},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireResponse(t, request(e.router, tt.method, tt.path), http.StatusNotFound, tt.body)
		})
	}
}

func TestStudyLogHandler_NotFoundMessage(t *testing.T) {
	e := newEnv(t)
	tests := []struct {
		name, path, body string
	}{
		{"タスク", fmt.Sprintf("/tasks/0/units/%d/study_logs/1", e.tasks.unitID), taskNotFoundBody},
		{"単元", fmt.Sprintf("/tasks/%d/units/0/study_logs/1", e.tasks.taskID), unitNotFoundBody},
		{"学習記録", e.logPath(0), studyLogNotFoundBody},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := request(e.router, http.MethodPatch, tt.path)

			requireResponse(t, w, http.StatusNotFound, tt.body)
		})
	}
}
