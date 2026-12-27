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

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const goalsPath = "/api/v1/student/goals"

// fakeTaskDirectory は、決まった状態を返す TaskDirectory です。
type fakeTaskDirectory struct {
	statuses application.TaskStatusSet
	err      error
	// onFind は、呼び出しのたびに実行します。
	onFind    func(ctx context.Context)
	forUpdate []bool
}

func (f *fakeTaskDirectory) FindTaskStatusesByGoalID(
	ctx context.Context, _ uint, forUpdate bool,
) (application.TaskStatusSet, error) {
	f.forUpdate = append(f.forUpdate, forUpdate)
	if f.onFind != nil {
		f.onFind(ctx)
	}

	return f.statuses, f.err
}

// fakeUnitDirectory は、呼び出しを記録して、要求された識別子の単元を返す UnitDirectory です。
type fakeUnitDirectory struct {
	err   error
	calls [][]uint
}

func (f *fakeUnitDirectory) FindUnitsByIDs(
	_ context.Context, ids []uint,
) ([]application.UnitRef, error) {
	f.calls = append(f.calls, ids)
	if f.err != nil {
		return nil, f.err
	}

	units := make([]application.UnitRef, 0, len(ids))
	for _, id := range ids {
		units = append(units, application.UnitRef{
			ID: id, CourseID: 7, UnitName: "単元", CourseLevelNumber: 2, CourseLevelName: "標準",
		})
	}

	return units, nil
}

type env struct {
	t      *testing.T
	db     *gorm.DB
	router *gin.Engine
	tasks  *fakeTaskDirectory
	units  *fakeUnitDirectory
	userID uint
}

func openGoalDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.TaskUnits)

	return db
}

// newRouter は、operator を current user にして、Handler を登録したルーターを返します。
// operator が 0 の場合は current user を設定しません。
func newRouter(h *handler.GoalHandler, operator *uint) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.Use(func(c *gin.Context) {
		if *operator != 0 {
			user := currentuser.User{AccountID: *operator, Role: "student"}
			c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
		}
	})
	router.GET(goalsPath, h.ListGoals)
	router.GET(goalsPath+"/:id", h.ShowGoal)
	router.POST(goalsPath, h.CreateGoal)
	router.PATCH(goalsPath+"/:id", h.UpdateGoal)
	router.DELETE(goalsPath+"/:id", h.DeleteGoal)

	return router
}

func newEnvOn(t *testing.T, db *gorm.DB) *env {
	t.Helper()

	e := &env{t: t, db: db, tasks: &fakeTaskDirectory{}, units: &fakeUnitDirectory{}}
	h := handler.NewGoalHandler(db, application.NewGoalStore(db), e.tasks, e.units)
	e.router = newRouter(h, &e.userID)

	return e
}

func newEnv(t *testing.T) *env {
	t.Helper()

	e := newEnvOn(t, testdb.Begin(t, openGoalDB(t)))
	e.userID = e.student()

	return e
}

func (e *env) student() uint {
	e.t.Helper()

	suffix := testdb.Unique(e.t)

	return testdb.Insert(e.t, e.db, testdb.Users, map[string]any{
		"email": "goal" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
}

func (e *env) goal(userID uint, extra map[string]any) uint {
	e.t.Helper()

	values := map[string]any{"user_id": userID, "title": "目標", "due_date": "2026-12-27"}
	for k, v := range extra {
		values[k] = v
	}

	return testdb.Insert(e.t, e.db, testdb.Goals, values)
}

func (e *env) task(goalID uint, extra map[string]any) uint {
	e.t.Helper()

	values := map[string]any{
		"user_id": e.userID, "goal_id": goalID, "title": "タスク", "content": "内容",
	}
	for k, v := range extra {
		values[k] = v
	}

	return testdb.Insert(e.t, e.db, testdb.Tasks, values)
}

// unit は、単元を1件作ってタスクに紐づけます。
func (e *env) unit(taskID uint) uint {
	e.t.Helper()

	subject := testdb.Insert(e.t, e.db, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(e.t)})
	course := testdb.Insert(e.t, e.db, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	unit := testdb.Insert(e.t, e.db, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "単元"})
	testdb.Insert(e.t, e.db, testdb.TaskUnits, map[string]any{"task_id": taskID, "unit_id": unit})

	return unit
}

func (e *env) request(method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)

	return w
}

func goalPath(id uint) string { return fmt.Sprintf("%s/%d", goalsPath, id) }

// goalRow は、goals の行を DB の値のまま読んだものです。
type goalRow struct {
	ID          uint
	Title       string
	Description *string
	DueDate     *time.Time
	Status      int
	DeletedAt   *time.Time
}

func (e *env) row(id uint) goalRow {
	e.t.Helper()

	var row goalRow
	err := e.db.Raw("SELECT id, title, description, due_date, status, deleted_at"+
		" FROM goals WHERE id = ?", id).Scan(&row).Error
	if err != nil {
		e.t.Fatalf("目標の行の取得に失敗しました: %v", err)
	}

	return row
}

func (e *env) goalCount() int64 {
	e.t.Helper()

	var n int64
	err := e.db.Raw("SELECT COUNT(*) FROM goals WHERE user_id = ?", e.userID).Scan(&n).Error
	if err != nil {
		e.t.Fatalf("目標の件数の取得に失敗しました: %v", err)
	}

	return n
}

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

type unitBody struct {
	ID       uint   `json:"id"`
	CourseID uint   `json:"course_id"`
	UnitName string `json:"unit_name"`
	Course   struct {
		ID          uint   `json:"id"`
		LevelNumber int    `json:"level_number"`
		LevelName   string `json:"level_name"`
	} `json:"course"`
}

type goalBody struct {
	ID          uint    `json:"id"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	Status      string  `json:"status"`
	DueDate     *string `json:"due_date"`
	Tasks       []struct {
		ID          uint       `json:"id"`
		Priority    string     `json:"priority"`
		Status      string     `json:"status"`
		CompletedAt *string    `json:"completed_at"`
		Units       []unitBody `json:"units"`
	} `json:"tasks"`
}

type listBody struct {
	Goals []goalBody `json:"goals"`
	Meta  struct {
		CurrentPage int `json:"current_page"`
		TotalPages  int `json:"total_pages"`
		TotalCount  int `json:"total_count"`
		PerPage     int `json:"per_page"`
	} `json:"meta"`
}

func (e *env) list(query string) listBody {
	e.t.Helper()

	w := e.request(http.MethodGet, goalsPath+query, "")
	if w.Code != http.StatusOK {
		e.t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}

	return decode[listBody](e.t, w)
}

func (e *env) goals(n int) []uint {
	e.t.Helper()

	ids := make([]uint, 0, n)
	for range n {
		ids = append(ids, e.goal(e.userID, nil))
	}

	return ids
}

func TestGoalHandler_ListGoals(t *testing.T) {
	t.Run("goalsとmetaを返す", assertListReturnsGoalsAndMeta)
	t.Run("per_page未指定は5件", assertListDefaultPerPage)
	t.Run("per_pageの上限は100", assertListMaxPerPage)
	t.Run("不正なpageは1ページ目", assertListInvalidPage)
	t.Run("0件は空配列", assertListEmpty)
	t.Run("0件はtotal_pagesが0", assertListEmptyTotalPages)
	t.Run("単元の取得は1回", assertListUnitsOnce)
}

func assertListReturnsGoalsAndMeta(t *testing.T) {
	e := newEnv(t)
	notStarted := e.goal(e.userID, map[string]any{"due_date": "2026-12-01"})
	inProgress := e.goal(e.userID, map[string]any{"due_date": "2026-12-02", "status": 1})
	completed := e.goal(e.userID, map[string]any{"due_date": "2026-12-03", "status": 2})
	e.goal(e.student(), nil)

	w := e.request(http.MethodGet, goalsPath, "")

	keys := decode[map[string]json.RawMessage](t, w)
	if w.Code != http.StatusOK || len(keys) != 2 || keys["goals"] == nil || keys["meta"] == nil {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	body := decode[listBody](t, w)
	var got []string
	for _, g := range body.Goals {
		got = append(got, fmt.Sprintf("%d:%s", g.ID, g.Status))
	}
	want := []string{
		fmt.Sprintf("%d:not_started", notStarted), fmt.Sprintf("%d:in_progress", inProgress),
		fmt.Sprintf("%d:completed", completed),
	}
	if !slices.Equal(got, want) || body.Meta.TotalCount != 3 || body.Meta.TotalPages != 1 {
		t.Errorf("goals = %v, meta = %+v, want %v", got, body.Meta, want)
	}
}

func assertListDefaultPerPage(t *testing.T) {
	e := newEnv(t)
	ids := e.goals(6)

	for _, query := range []string{"", "?per_page=0", "?per_page=-1", "?per_page=abc", "?per_page="} {
		body := e.list(query)
		if len(body.Goals) != 5 || body.Meta.PerPage != 5 || body.Meta.TotalPages != 2 {
			t.Errorf("%q: 件数 = %d, meta = %+v", query, len(body.Goals), body.Meta)
		}
	}

	body := e.list("?page=2")
	if len(body.Goals) != 1 || body.Goals[0].ID != ids[5] || body.Meta.CurrentPage != 2 {
		t.Errorf("2ページ目 = %+v, meta = %+v", body.Goals, body.Meta)
	}
}

func assertListMaxPerPage(t *testing.T) {
	e := newEnv(t)
	e.goals(101)

	for query, want := range map[string]int{
		"?per_page=2": 2, "?per_page=100": 100, "?per_page=101": 100,
		"?per_page=99999999999999999999": 100,
		// 先頭の整数部分を読む
		"?per_page=3abc": 3,
	} {
		body := e.list(query)
		if len(body.Goals) != want || body.Meta.PerPage != want {
			t.Errorf("%q: 件数 = %d, per_page = %d, want %d", query, len(body.Goals),
				body.Meta.PerPage, want)
		}
	}
}

func assertListInvalidPage(t *testing.T) {
	e := newEnv(t)
	ids := e.goals(2)

	for _, query := range []string{"?page=0", "?page=-2", "?page=abc", "?page=", "?page[]=2"} {
		body := e.list(query + "&per_page=1")
		if body.Meta.CurrentPage != 1 || len(body.Goals) != 1 || body.Goals[0].ID != ids[0] {
			t.Errorf("%q: goals = %+v, meta = %+v", query, body.Goals, body.Meta)
		}
	}
}

func assertListEmpty(t *testing.T) {
	e := newEnv(t)

	w := e.request(http.MethodGet, goalsPath, "")

	requireResponse(t, w, http.StatusOK,
		`{"goals":[],"meta":{"current_page":1,"total_pages":0,"total_count":0,"per_page":5}}`)
}

func assertListEmptyTotalPages(t *testing.T) {
	e := newEnv(t)
	e.goal(e.userID, map[string]any{"deleted_at": time.Now().UTC()})

	if body := e.list("?page=3"); body.Meta.TotalPages != 0 || body.Meta.CurrentPage != 3 {
		t.Errorf("meta = %+v, want total_pages=0, current_page=3", body.Meta)
	}
}

func assertListUnitsOnce(t *testing.T) {
	e := newEnv(t)
	var want []uint
	for range 3 {
		goalID := e.goal(e.userID, nil)
		for range 2 {
			want = append(want, e.unit(e.task(goalID, nil)))
		}
	}

	body := e.list("")

	if len(e.units.calls) != 1 {
		t.Fatalf("単元の取得 = %d回, want 1", len(e.units.calls))
	}
	called := slices.Clone(e.units.calls[0])
	slices.Sort(called)
	if !slices.Equal(called, want) {
		t.Errorf("取得した識別子 = %v, want %v", called, want)
	}
	for _, g := range body.Goals {
		for _, task := range g.Tasks {
			if len(task.Units) != 1 {
				t.Errorf("タスク%dの単元 = %+v", task.ID, task.Units)
			}
		}
	}
}

func TestGoalHandler_ShowGoal(t *testing.T) {
	t.Run("目標とタスクを返す", assertShowReturnsGoal)
	t.Run("見つからないと404", assertShowNotFound)
	t.Run("整数でないidとNULLの説明", assertShowInvalidIDAndNull)
}

func assertShowReturnsGoal(t *testing.T) {
	e := newEnv(t)
	goalID := e.goal(e.userID, map[string]any{"description": "説明", "status": 1})
	taskID := e.task(goalID, map[string]any{
		"status": 2, "completed_at": time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC),
	})
	unitID := e.unit(taskID)

	w := e.request(http.MethodGet, goalPath(goalID), "")

	body := decode[goalBody](t, w)
	if w.Code != http.StatusOK || body.ID != goalID || body.Status != "in_progress" ||
		body.DueDate == nil || *body.DueDate != "2026/12/27" || len(body.Tasks) != 1 {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	task := body.Tasks[0]
	if task.ID != taskID || task.Priority != "normal" || task.Status != "completed" ||
		task.CompletedAt == nil || *task.CompletedAt != "2027/01/01" {
		t.Errorf("task = %+v", task)
	}
	wantUnit := fmt.Sprintf(`"units":[{"id":%d,"course_id":7,"unit_name":"単元",`+
		`"course":{"id":7,"level_number":2,"level_name":"標準"}}]`, unitID)
	if !strings.Contains(w.Body.String(), wantUnit) || len(e.units.calls) != 1 {
		t.Errorf("body = %s, 単元の取得 = %d回", w.Body.String(), len(e.units.calls))
	}
}

func assertShowNotFound(t *testing.T) {
	e := newEnv(t)
	others := e.goal(e.student(), nil)
	deleted := e.goal(e.userID, map[string]any{"deleted_at": time.Now().UTC()})

	for _, id := range []uint{others, deleted, 0} {
		requireResponse(t, e.request(http.MethodGet, goalPath(id), ""),
			http.StatusNotFound, `{"errors":["目標が見つかりません"]}`)
	}
}

func assertShowInvalidIDAndNull(t *testing.T) {
	e := newEnv(t)
	goalID := e.goal(e.userID, map[string]any{"due_date": nil})

	for _, id := range []string{"abc", "-1", "99999999999999999999"} {
		requireResponse(t, e.request(http.MethodGet, goalsPath+"/"+id, ""),
			http.StatusNotFound, `{"errors":["目標が見つかりません"]}`)
	}

	requireResponse(t, e.request(http.MethodGet, goalPath(goalID), ""), http.StatusOK,
		fmt.Sprintf(`{"id":%d,"title":"目標","description":null,"status":"not_started",`+
			`"due_date":null,"tasks":[]}`, goalID))
}

// create は、goal の本文で目標を作り、201 で返った識別子の行を返します。
func (e *env) create(goal string) goalRow {
	e.t.Helper()

	w := e.request(http.MethodPost, goalsPath, `{"goal":`+goal+`}`)
	if w.Code != http.StatusCreated {
		e.t.Fatalf("status = %d, want 201（%s）", w.Code, w.Body.String())
	}

	return e.row(decode[uint](e.t, w))
}

// requireCreateError は、作成が失敗し、目標が作られないことを確かめます。
func (e *env) requireCreateError(body string, status int, want string) {
	e.t.Helper()

	requireResponse(e.t, e.request(http.MethodPost, goalsPath, body), status, want)
	if n := e.goalCount(); n != 0 {
		e.t.Errorf("目標が%d件作られました", n)
	}
}

const (
	validGoal          = `{"title":"目標","description":"説明","due_date":"2026-12-27"}`
	titleMessage       = `"タイトルを入力してください"`
	dueDateMessage     = `"期限を入力してください"`
	invalidDateMessage = `"期限は正しい日付を入力してください"`
	missingKeyBody     = `{"errors":["必須パラメータ「goal」がありません"]}`
	malformedBody      = `{"errors":["リクエストの形式が正しくありません"]}`
)

func errorsBody(messages ...string) string {
	return `{"errors":[` + strings.Join(messages, ",") + `]}`
}

func TestGoalHandler_CreateGoal(t *testing.T) {
	t.Run("識別子を201で返す", assertCreateReturnsID)
	t.Run("statusはnot_started", assertCreateNotStarted)
	t.Run("未入力は2件", assertCreateBlank)
	t.Run("不正な日付は422", assertCreateInvalidDate)
	t.Run("400の条件", assertCreateBadRequest)
	t.Run("メッセージの順序", assertCreateMessageOrder)
	t.Run("文字列でない値", assertCreateNonString)
	t.Run("タイトルの文言", func(t *testing.T) {
		newEnv(t).requireCreateError(`{"goal":{"due_date":"2026-12-27"}}`,
			http.StatusUnprocessableEntity, errorsBody(titleMessage))
	})
	t.Run("期限の文言", func(t *testing.T) {
		newEnv(t).requireCreateError(`{"goal":{"title":"目標"}}`,
			http.StatusUnprocessableEntity, errorsBody(dueDateMessage))
	})
	t.Run("不正な日付の文言", func(t *testing.T) {
		newEnv(t).requireCreateError(`{"goal":{"title":"目標","due_date":"12/27"}}`,
			http.StatusUnprocessableEntity, errorsBody(invalidDateMessage))
	})
	t.Run("必須パラメータの文言", func(t *testing.T) {
		newEnv(t).requireCreateError(`{}`, http.StatusBadRequest, missingKeyBody)
	})
	t.Run("読めない本文の文言", func(t *testing.T) {
		newEnv(t).requireCreateError(`{"goal":`, http.StatusBadRequest, malformedBody)
	})
}

func assertCreateReturnsID(t *testing.T) {
	e := newEnv(t)

	row := e.create(validGoal)

	if row.ID == 0 || row.Title != "目標" || row.Description == nil || *row.Description != "説明" ||
		row.DueDate == nil || row.DueDate.Format(time.DateOnly) != "2026-12-27" || e.goalCount() != 1 {
		t.Errorf("row = %+v", row)
	}
}

func assertCreateNotStarted(t *testing.T) {
	e := newEnv(t)

	row := e.create(`{"title":"目標","due_date":"2026-12-27","status":"completed"}`)

	if row.Status != 0 || row.Description != nil {
		t.Errorf("row = %+v, want status=0, description=NULL", row)
	}
}

func assertCreateBlank(t *testing.T) {
	e := newEnv(t)

	for _, goal := range []string{
		`{"title":"","due_date":""}`, `{"title":null}`, `{"title":"　","due_date":"　"}`,
	} {
		e.requireCreateError(`{"goal":`+goal+`}`, http.StatusUnprocessableEntity,
			errorsBody(titleMessage, dueDateMessage))
	}
}

func assertCreateInvalidDate(t *testing.T) {
	e := newEnv(t)

	for _, date := range []string{"abc", "2026-02-30", "Monday"} {
		e.requireCreateError(`{"goal":{"title":"目標","due_date":"`+date+`"}}`,
			http.StatusUnprocessableEntity, errorsBody(invalidDateMessage))
	}
}

func assertCreateBadRequest(t *testing.T) {
	e := newEnv(t)

	for _, body := range []string{
		``, `  `, `{}`, `null`, `[]`, `"x"`, `{"goal":null}`, `{"goal":{}}`, `{"goal":"x"}`,
		`{"goal":{"status":"completed"}}`,
	} {
		e.requireCreateError(body, http.StatusBadRequest, missingKeyBody)
	}

	for _, body := range []string{`{`, `goal`, `{"goal":{}}x`} {
		e.requireCreateError(body, http.StatusBadRequest, malformedBody)
	}

	e.requireCreateError(`{"goal":{"title":null}}`, http.StatusUnprocessableEntity,
		errorsBody(titleMessage, dueDateMessage))
}

func assertCreateMessageOrder(t *testing.T) {
	e := newEnv(t)

	e.requireCreateError(`{"goal":{"title":"","due_date":"abc"}}`,
		http.StatusUnprocessableEntity, errorsBody(invalidDateMessage, titleMessage))
}

func assertCreateNonString(t *testing.T) {
	e := newEnv(t)

	for goal, want := range map[string]string{
		`{"title":123,"due_date":"2026-12-27"}`:   "123",
		`{"title":true,"due_date":20261227}`:      "t",
		`{"title":false,"due_date":"2026-12-27"}`: "f",
	} {
		if row := e.create(goal); row.Title != want {
			t.Errorf("%s: title = %q, want %q", goal, row.Title, want)
		}
	}

	requireResponse(t, e.request(http.MethodPost, goalsPath,
		`{"goal":{"title":"目標","due_date":true}}`),
		http.StatusUnprocessableEntity, errorsBody(invalidDateMessage))
}

func TestGoalHandler_UpdateGoal(t *testing.T) {
	t.Run("識別子を200で返す", assertUpdateReturnsID)
	t.Run("statusは変わらない", assertUpdateKeepsStatus)
	t.Run("未入力は422", assertUpdateBlank)
	t.Run("不正な日付は期限を変えない", assertUpdateInvalidDate)
	t.Run("他の生徒は本文より先に404", assertUpdateOthers)
}

func assertUpdateReturnsID(t *testing.T) {
	e := newEnv(t)
	goalID := e.goal(e.userID, map[string]any{"description": "説明"})

	w := e.request(http.MethodPatch, goalPath(goalID),
		`{"goal":{"title":"変更後","due_date":"2027/1/2"}}`)

	requireResponse(t, w, http.StatusOK, fmt.Sprint(goalID))
	row := e.row(goalID)
	if row.Title != "変更後" || row.Description != nil ||
		row.DueDate == nil || row.DueDate.Format(time.DateOnly) != "2027-01-02" {
		t.Errorf("row = %+v", row)
	}
}

func assertUpdateKeepsStatus(t *testing.T) {
	e := newEnv(t)
	goalID := e.goal(e.userID, map[string]any{"status": 1})

	w := e.request(http.MethodPatch, goalPath(goalID),
		`{"goal":{"title":"変更後","due_date":"2026-12-27","status":"completed"}}`)

	if row := e.row(goalID); w.Code != http.StatusOK || row.Status != 1 {
		t.Errorf("status = %d, row = %+v, want 200, status=1", w.Code, row)
	}
}

func assertUpdateBlank(t *testing.T) {
	e := newEnv(t)
	goalID := e.goal(e.userID, nil)

	requireResponse(t, e.request(http.MethodPatch, goalPath(goalID), `{"goal":{"title":""}}`),
		http.StatusUnprocessableEntity, errorsBody(titleMessage, dueDateMessage))
	requireResponse(t, e.request(http.MethodPatch, goalPath(goalID), `{}`),
		http.StatusBadRequest, missingKeyBody)
	requireResponse(t, e.request(http.MethodPatch, goalPath(goalID), `{`),
		http.StatusBadRequest, malformedBody)

	if row := e.row(goalID); row.Title != "目標" || row.DueDate == nil {
		t.Errorf("row = %+v, want 変更なし", row)
	}
}

func assertUpdateInvalidDate(t *testing.T) {
	e := newEnv(t)
	goalID := e.goal(e.userID, nil)

	w := e.request(http.MethodPatch, goalPath(goalID),
		`{"goal":{"title":"変更後","due_date":"abc"}}`)

	requireResponse(t, w, http.StatusUnprocessableEntity, errorsBody(invalidDateMessage))
	if row := e.row(goalID); row.Title != "目標" || row.DueDate == nil ||
		row.DueDate.Format(time.DateOnly) != "2026-12-27" {
		t.Errorf("row = %+v, want 変更なし", row)
	}
}

func assertUpdateOthers(t *testing.T) {
	e := newEnv(t)
	others := e.goal(e.student(), nil)
	deleted := e.goal(e.userID, map[string]any{"deleted_at": time.Now().UTC()})
	paths := []string{
		goalPath(others), goalPath(deleted), goalPath(0),
		goalsPath + "/abc", goalsPath + "/-1", goalsPath + "/99999999999999999999",
	}

	for _, path := range paths {
		for _, body := range []string{
			`{}`, `{`, `{"goal":{"title":"変更後","due_date":"2027-01-01"}}`,
		} {
			requireResponse(t, e.request(http.MethodPatch, path, body),
				http.StatusNotFound, `{"errors":["目標が見つかりません"]}`)
		}
	}

	for _, id := range []uint{others, deleted} {
		if row := e.row(id); row.Title != "目標" {
			t.Errorf("row = %+v, want 変更なし", row)
		}
	}
}

func TestGoalHandler_DeleteGoal(t *testing.T) {
	t.Run("タスクなしは204", func(t *testing.T) { assertDeletes(t, nil) })
	t.Run("未着手だけなら削除", func(t *testing.T) {
		assertDeletes(t, application.TaskStatusSet{"not_started", "not_started"})
	})
	t.Run("進行中があると422", func(t *testing.T) { assertRejectsDelete(t, "in_progress") })
	t.Run("見つからないと404", assertDeleteNotFound)
	t.Run("削除できない文言", func(t *testing.T) { assertRejectsDelete(t, "completed") })
	t.Run("判定と削除は同じトランザクション", assertDeleteInOneTx)
}

func assertDeletes(t *testing.T, statuses application.TaskStatusSet) {
	t.Helper()

	e := newEnv(t)
	goalID := e.goal(e.userID, nil)
	for range statuses {
		e.task(goalID, nil)
	}
	e.tasks.statuses = statuses

	w := e.request(http.MethodDelete, goalPath(goalID), "")

	requireResponse(t, w, http.StatusNoContent, "")
	if row := e.row(goalID); row.DeletedAt == nil {
		t.Errorf("row = %+v, want 論理削除", row)
	}
	if !slices.Equal(e.tasks.forUpdate, []bool{true}) {
		t.Errorf("forUpdate = %v, want [true]", e.tasks.forUpdate)
	}
}

func assertRejectsDelete(t *testing.T, status string) {
	t.Helper()

	e := newEnv(t)
	goalID := e.goal(e.userID, nil)
	e.tasks.statuses = application.TaskStatusSet{"not_started", status}

	w := e.request(http.MethodDelete, goalPath(goalID), "")

	requireResponse(t, w, http.StatusUnprocessableEntity,
		`{"errors":["進行中または完了のタスクがあるため削除できません"]}`)
	if row := e.row(goalID); row.DeletedAt != nil {
		t.Errorf("deleted_at = %v, want NULL", row.DeletedAt)
	}
}

func assertDeleteNotFound(t *testing.T) {
	e := newEnv(t)
	others := e.goal(e.student(), nil)

	for _, path := range []string{goalPath(others), goalPath(0), goalsPath + "/abc"} {
		requireResponse(t, e.request(http.MethodDelete, path, ""),
			http.StatusNotFound, `{"errors":["目標が見つかりません"]}`)
	}
	if row := e.row(others); row.DeletedAt != nil || len(e.tasks.forUpdate) != 0 {
		t.Errorf("row = %+v, タスクの参照 = %v", row, e.tasks.forUpdate)
	}
}

// assertDeleteInOneTx は、目標の行のロック・タスクの状態の参照・削除が、同じトランザクションの接続で行われることを
// 確かめます。
func assertDeleteInOneTx(t *testing.T) {
	db := openGoalDB(t)
	e := newEnvOn(t, db)

	var goalID uint
	err := db.Transaction(func(tx *gorm.DB) error {
		setup := &env{t: t, db: tx}
		e.userID = setup.student()
		goalID = setup.goal(e.userID, nil)

		return nil
	})
	if err != nil {
		t.Fatalf("テストデータの作成に失敗しました: %v", err)
	}
	t.Cleanup(func() {
		if delErr := db.Exec("DELETE FROM goals WHERE id = ?", goalID).Error; delErr != nil {
			t.Errorf("目標の削除に失敗しました: %v", delErr)
		}
		if delErr := db.Exec("DELETE FROM users WHERE id = ?", e.userID).Error; delErr != nil {
			t.Errorf("利用者の削除に失敗しました: %v", delErr)
		}
	})

	var lockPool, findPool, updatePool gorm.ConnPool
	err = db.Callback().Query().After("gorm:query").Register("test:lock_pool", func(d *gorm.DB) {
		query := d.Statement.SQL.String()
		if strings.Contains(query, "`goals`") && strings.Contains(query, "FOR UPDATE") {
			lockPool = d.Statement.ConnPool
		}
	})
	if err != nil {
		t.Fatalf("コールバックの登録に失敗しました: %v", err)
	}
	e.tasks.onFind = func(ctx context.Context) {
		findPool = gormtx.DBFromContext(ctx, db).Statement.ConnPool
	}
	err = db.Callback().Update().After("gorm:update").Register("test:pool", func(d *gorm.DB) {
		updatePool = d.Statement.ConnPool
	})
	if err != nil {
		t.Fatalf("コールバックの登録に失敗しました: %v", err)
	}

	requireResponse(t, e.request(http.MethodDelete, goalPath(goalID), ""), http.StatusNoContent, "")

	_, inTx := updatePool.(gorm.TxCommitter)
	if !inTx || lockPool != updatePool || findPool != updatePool {
		t.Errorf("接続 = ロック %p・参照 %p・削除 %T(%p), want 同じトランザクション",
			lockPool, findPool, updatePool, updatePool)
	}
}

func TestGoalHandler_RequiresUser(t *testing.T) {
	e := newEnvOn(t, nil)

	for method, path := range map[string]string{
		http.MethodGet: goalsPath, http.MethodPost: goalsPath,
		http.MethodPatch: goalPath(1), http.MethodDelete: goalPath(1),
	} {
		requireResponse(t, e.request(method, path, ""),
			http.StatusUnauthorized, `{"errors":["ログインしてください"]}`)
	}
	requireResponse(t, e.request(http.MethodGet, goalPath(1), ""),
		http.StatusUnauthorized, `{"errors":["ログインしてください"]}`)
}

func TestGoalHandler_InternalErrors(t *testing.T) {
	const internal = `{"errors":["internal server error"]}`
	failure := errors.New("失敗")

	t.Run("単元の取得の失敗", func(t *testing.T) {
		e := newEnv(t)
		goalID := e.goal(e.userID, nil)
		e.units.err = failure

		for _, path := range []string{goalsPath, goalPath(goalID)} {
			requireResponse(t, e.request(http.MethodGet, path, ""),
				http.StatusInternalServerError, internal)
		}
	})

	t.Run("タスクの状態の取得の失敗", func(t *testing.T) {
		e := newEnv(t)
		goalID := e.goal(e.userID, nil)
		e.tasks.err = failure

		requireResponse(t, e.request(http.MethodDelete, goalPath(goalID), ""),
			http.StatusInternalServerError, internal)
		if row := e.row(goalID); row.DeletedAt != nil {
			t.Errorf("deleted_at = %v, want NULL", row.DeletedAt)
		}
	})

	t.Run("DBの失敗", func(t *testing.T) {
		db := openGoalDB(t)
		sqlDB, err := db.DB()
		if err != nil {
			t.Fatalf("接続の取得に失敗しました: %v", err)
		}
		if err = sqlDB.Close(); err != nil {
			t.Fatalf("接続を閉じられませんでした: %v", err)
		}
		e := newEnvOn(t, db)
		e.userID = 1

		for _, c := range []struct{ method, path, body string }{
			{http.MethodGet, goalsPath, ""},
			{http.MethodGet, goalPath(1), ""},
			{http.MethodPost, goalsPath, `{"goal":` + validGoal + `}`},
			{http.MethodPatch, goalPath(1), `{"goal":` + validGoal + `}`},
			{http.MethodDelete, goalPath(1), ""},
		} {
			requireResponse(t, e.request(c.method, c.path, c.body),
				http.StatusInternalServerError, internal)
		}
	})
}

// deleteError は、ctx で削除を呼び、Handlerが登録したエラーを返します。
func (e *env) deleteError(ctx context.Context, id uint) error {
	e.t.Helper()

	var got error
	router := gin.New()
	router.Use(func(c *gin.Context) {
		user := currentuser.User{AccountID: e.userID, Role: "student"}
		c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
		c.Next()
		if last := c.Errors.Last(); last != nil {
			got = last.Err
		}
	})
	h := handler.NewGoalHandler(e.db, application.NewGoalStore(e.db), e.tasks, e.units)
	router.DELETE(goalsPath+"/:id", h.DeleteGoal)
	req := httptest.NewRequestWithContext(ctx, http.MethodDelete, goalPath(id), nil)
	router.ServeHTTP(httptest.NewRecorder(), req)

	return got
}

func TestGoalHandler_DeleteGoalErrorWrapping(t *testing.T) {
	const message = "目標の削除処理に失敗しました"

	requireWrapped := func(t *testing.T, err, want error) {
		t.Helper()

		if !errors.Is(err, want) || !strings.HasPrefix(err.Error(), message) ||
			strings.Count(err.Error(), message) != 1 {
			t.Errorf("error = %v, want %q で始まる %v", err, message, want)
		}
	}

	t.Run("開始の失敗", func(t *testing.T) {
		e := newEnvOn(t, openGoalDB(t))
		e.userID = 1
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		requireWrapped(t, e.deleteError(ctx, 1), context.Canceled)
	})

	t.Run("内側の失敗", func(t *testing.T) {
		e := newEnv(t)
		goalID := e.goal(e.userID, nil)
		e.tasks.err = errors.New("失敗")

		requireWrapped(t, e.deleteError(t.Context(), goalID), e.tasks.err)
	})
}

func TestGoalHandler_UpdateGoalWrites(t *testing.T) {
	const (
		same       = `"title":"目標","description":"説明","due_date":"2026-12-27"`
		sameNoNote = `"title":"目標","description":null,"due_date":"2026/12/27"`
		emptyNote  = `"title":"目標","description":"","due_date":"2026-12-27"`
		newTitle   = `"title":"変更後","description":"説明","due_date":"2026-12-27"`
		newNote    = `"title":"目標","description":"変更後","due_date":"2026-12-27"`
		newDueDate = `"title":"目標","description":"説明","due_date":"2026-12-28"`
	)
	note := "説明"
	tests := []struct {
		name        string
		description *string
		goal        string
		writes      bool
	}{
		{name: "同じ値は書き込まない", description: &note, goal: same},
		{name: "説明がNULLの同じ値は書き込まない", goal: sameNoNote},
		{name: "titleの変更", description: &note, goal: newTitle, writes: true},
		{name: "descriptionの変更", description: &note, goal: newNote, writes: true},
		{name: "descriptionをnullにする", description: &note, goal: sameNoNote, writes: true},
		{name: "descriptionをnullから空文字にする", goal: emptyNote, writes: true},
		{name: "due_dateの変更", description: &note, goal: newDueDate, writes: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnv(t)
			past := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
			goalID := e.goal(e.userID,
				map[string]any{"description": tt.description, "updated_at": past})

			w := e.request(http.MethodPatch, goalPath(goalID), `{"goal":{`+tt.goal+`}}`)

			requireResponse(t, w, http.StatusOK, fmt.Sprint(goalID))
			var updatedAt time.Time
			err := e.db.Raw("SELECT updated_at FROM goals WHERE id = ?", goalID).
				Scan(&updatedAt).Error
			if err != nil || updatedAt.After(past) != tt.writes {
				t.Errorf("updated_at = %v, err = %v, want 書き込み %v", updatedAt, err, tt.writes)
			}
		})
	}
}

func TestGoalHandler_DueDateYearZero(t *testing.T) {
	const goal = `{"goal":{"title":"目標","due_date":"0000-01-01"}}`

	t.Run("作成は422", func(t *testing.T) {
		newEnv(t).requireCreateError(goal,
			http.StatusUnprocessableEntity, errorsBody(invalidDateMessage))
	})

	t.Run("更新は422", func(t *testing.T) {
		e := newEnv(t)
		goalID := e.goal(e.userID, nil)

		requireResponse(t, e.request(http.MethodPatch, goalPath(goalID), goal),
			http.StatusUnprocessableEntity, errorsBody(invalidDateMessage))
		if row := e.row(goalID); row.DueDate == nil ||
			row.DueDate.Format(time.DateOnly) != "2026-12-27" {
			t.Errorf("row = %+v, want 変更なし", row)
		}
	})
}

func TestGoalHandler_DueDateYearOne(t *testing.T) {
	const goal = `{"title":"目標","due_date":"0001-01-01"}`
	requireSaved := func(t *testing.T, e *env, id uint) {
		t.Helper()

		if row := e.row(id); row.DueDate == nil || row.DueDate.Format(time.DateOnly) != "0001-01-01" {
			t.Errorf("row = %+v, want 期限日 0001-01-01", row)
		}
		w := e.request(http.MethodGet, goalPath(id), "")
		if body := decode[goalBody](t, w); body.DueDate == nil || *body.DueDate != "0001/01/01" {
			t.Errorf("body = %s", w.Body.String())
		}
	}

	t.Run("作成して読み戻せる", func(t *testing.T) {
		e := newEnv(t)

		requireSaved(t, e, e.create(goal).ID)
	})

	t.Run("更新して読み戻せる", func(t *testing.T) {
		e := newEnv(t)
		goalID := e.goal(e.userID, nil)

		requireResponse(t, e.request(http.MethodPatch, goalPath(goalID), `{"goal":`+goal+`}`),
			http.StatusOK, fmt.Sprint(goalID))
		requireSaved(t, e, goalID)
	})
}
