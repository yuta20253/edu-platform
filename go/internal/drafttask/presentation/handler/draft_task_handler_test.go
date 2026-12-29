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
	"strconv"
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
	router.POST(draftTasksPath, h.CreateDraftTask)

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

	units := contextadapter.NewUnitDirectory(curriculum.NewContext(e.db, nil))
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

// showEnv は、単元を1件持つ下書きタスクがある環境です。
type showEnv struct {
	*env
	id uint
}

func newShowEnv(t *testing.T) showEnv {
	t.Helper()

	e := newEnv(t)
	id := e.draftTask(e.userID, map[string]any{
		"goal_id": e.goalID, "priority": 5, "status": 1, "due_date": "2026-12-31",
		"memo": "見せないメモ",
	}, e.unit)

	return showEnv{env: e, id: id}
}

// found は、下書きタスクを取得して、200であることを確かめます。
func (e *env) found(t *testing.T, id uint) *httptest.ResponseRecorder {
	t.Helper()

	w := e.show(id)
	requireStatus(t, w, http.StatusOK)

	return w
}

func TestShowDraftTask(t *testing.T) {
	s := newShowEnv(t)
	for _, tt := range []struct {
		name   string
		assert func(t *testing.T, s showEnv)
	}{
		{"単元とコース", assertShowUnitAndCourse},
		{"メモを含まない", assertShowWithoutMemo},
		{"単元が無い", assertShowWithoutUnits},
		{"状態と優先度", assertShowStatusAndPriority},
		{"startedを含まない", assertShowWithoutStarted},
		{"論理削除済み", assertShowDeleted},
		{"見つからない", assertShowNotFound},
		{"数値でないid", assertShowNonNumericID},
		{"依存の失敗", assertShowDependencyError},
		{"未ログイン", assertShowUnauthenticated},
	} {
		t.Run(tt.name, func(t *testing.T) { tt.assert(t, s) })
	}
}

func assertShowUnitAndCourse(t *testing.T, s showEnv) {
	requireBody(t, s.found(t, s.id), fmt.Sprintf(
		`{"id":%d,"user_id":%d,"goal_id":%d,"title":"下書き","content":"内容",`+
			`"due_date":"2026/12/31","priority":"very_high","status":"in_progress",`+
			`"completed_at":null,"units":[{"id":%d,"course_id":%d,"unit_name":"方程式",`+
			`"course":{"id":%d,"level_number":2,"level_name":"標準"}}]}`,
		s.id, s.userID, s.goalID, s.unit, s.courseID, s.courseID))
}

func assertShowWithoutMemo(t *testing.T, s showEnv) {
	if body := s.found(t, s.id).Body.String(); strings.Contains(body, "memo") ||
		strings.Contains(body, "見せないメモ") {
		t.Errorf("本文にメモがあります: %s", body)
	}
}

func assertShowWithoutUnits(t *testing.T, s showEnv) {
	requireContains(t, s.found(t, s.draftTask(s.userID, nil)), `"units":[]`, `"goal_id":null`)
}

func assertShowStatusAndPriority(t *testing.T, s showEnv) {
	requireContains(t, s.found(t, s.id), `"status":"in_progress"`, `"priority":"very_high"`)
}

func assertShowWithoutStarted(t *testing.T, s showEnv) {
	// "not_started" の値ではなく、キーの有無を確かめる
	if body := s.found(t, s.id).Body.String(); strings.Contains(body, `"started":`) {
		t.Errorf("本文に started があります: %s", body)
	}
}

func assertShowDeleted(t *testing.T, s showEnv) {
	deleted := s.draftTask(s.userID, map[string]any{"deleted_at": time.Now().UTC()})
	requireContains(t, s.found(t, deleted), fmt.Sprintf(`"id":%d,`, deleted))
}

func assertShowNotFound(t *testing.T, s showEnv) {
	others := s.draftTask(s.student(), nil)
	for _, target := range []uint{others, others + 1000} {
		w := s.show(target)
		requireStatus(t, w, http.StatusNotFound)
		requireBody(t, w, `{"errors":["下書きタスクが見つかりません"]}`)
	}
}

func assertShowNonNumericID(t *testing.T, s showEnv) {
	w := s.request(http.MethodGet, draftTasksPath+"/abc", "")
	requireStatus(t, w, http.StatusNotFound)
	requireBody(t, w, `{"errors":["下書きタスクが見つかりません"]}`)
}

func assertShowDependencyError(t *testing.T, s showEnv) {
	router := newRouter(newHandler(s.db, failingUnits{}), &s.userID)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(
		http.MethodGet, fmt.Sprintf("%s/%d", draftTasksPath, s.id), nil))
	requireStatus(t, w, http.StatusInternalServerError)
}

func assertShowUnauthenticated(t *testing.T, s showEnv) {
	nobody := uint(0)
	router := newRouter(newHandler(s.db, failingUnits{}), &nobody)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, draftTasksPath+"/1", nil))
	requireStatus(t, w, http.StatusUnauthorized)
}

// allUnits は、どの単元も存在すると答える UnitDirectory です。
type allUnits struct{ failingUnits }

func (allUnits) ExistsAll(context.Context, application.UnitIDSet) (bool, error) {
	return true, nil
}

// body は、妥当な項目を overrides で置き換えた作成の本文を返します。
// 値は JSON の字面で、空文字列の項目はキーを持たせません。
func (e *env) body(overrides map[string]string) string {
	fields := map[string]string{
		"goal_id": fmt.Sprint(e.goalID), "title": `"題"`, "content": `"内容"`,
		"priority": "3", "due_date": `"2026-12-31"`,
		"unit_ids": fmt.Sprintf("[%d]", e.unit),
	}
	maps.Copy(fields, overrides)

	items := []string{}
	for _, key := range slices.Sorted(maps.Keys(fields)) {
		if fields[key] != "" {
			items = append(items, `"`+key+`":`+fields[key])
		}
	}

	return `{"draft_task":{` + strings.Join(items, ",") + `}}`
}

func (e *env) create(body string) *httptest.ResponseRecorder {
	return e.request(http.MethodPost, draftTasksPath, body)
}

// count は、ログイン中の生徒の下書きタスクと、その単元の関連付けの件数を返します。
func (e *env) count() (draftTasks, links int64) {
	e.t.Helper()

	err := e.db.Raw("SELECT COUNT(*) FROM draft_tasks WHERE user_id = ?", e.userID).
		Scan(&draftTasks).Error
	if err != nil {
		e.t.Fatalf("件数の取得に失敗しました: %v", err)
	}
	err = e.db.Raw("SELECT COUNT(*) FROM draft_task_units WHERE draft_task_id IN "+
		"(SELECT id FROM draft_tasks WHERE user_id = ?)", e.userID).Scan(&links).Error
	if err != nil {
		e.t.Fatalf("件数の取得に失敗しました: %v", err)
	}

	return draftTasks, links
}

// requireCreated は、201で識別子が返り、単元が links 件関連付くことを確かめて、識別子を返します。
func (e *env) requireCreated(w *httptest.ResponseRecorder, links int) uint {
	e.t.Helper()

	requireStatus(e.t, w, http.StatusCreated)
	id, err := strconv.ParseUint(w.Body.String(), 10, 64)
	if err != nil || id == 0 {
		e.t.Fatalf("本文 = %s, want 識別子", w.Body.String())
	}

	var got int
	query := "SELECT COUNT(*) FROM draft_task_units WHERE draft_task_id = ?"
	if err = e.db.Raw(query, id).Scan(&got).Error; err != nil || got != links {
		e.t.Errorf("単元の関連付け = %d件（%v）, want %d件", got, err, links)
	}

	return uint(id)
}

// requireErrors は、422で messages がこの順に返り、何も保存されないことを確かめます。
func (e *env) requireErrors(body string, messages ...string) {
	e.t.Helper()

	before, beforeLinks := e.count()
	w := e.create(body)
	requireStatus(e.t, w, http.StatusUnprocessableEntity)
	want, err := json.Marshal(map[string][]string{"errors": messages})
	if err != nil {
		e.t.Fatalf("Marshal() error = %v", err)
	}
	requireBody(e.t, w, string(want))
	if after, afterLinks := e.count(); after != before || afterLinks != beforeLinks {
		e.t.Errorf("下書きタスクが保存されています: %d件・関連付け%d件", after, afterLinks)
	}
}

// 作成の検証で返るメッセージです。
const (
	goalNotOwned = "目標が不正です"
	unitNotFound = "単元に不正な値が含まれています"
	noTitle      = "タイトルを入力してください"
)

// othersGoal は、他の生徒の目標を作り、その識別子を JSON の字面で返します。
func (e *env) othersGoal() string {
	e.t.Helper()

	return fmt.Sprint(e.goal(e.student()))
}

func TestCreateDraftTask(t *testing.T) {
	e := newEnv(t)
	for _, tt := range []struct {
		name   string
		assert func(t *testing.T, e *env)
	}{
		{"作成", assertCreate},
		{"単元なし", assertCreateWithoutUnits},
		{"全項目が未入力", assertCreateAllBlank},
		{"必須パラメータと壊れた本文", assertCreateBadRequest},
		{"緩い型の入力", assertCreateLooseInput},
		{"単元の重複", assertCreateDuplicatedUnits},
		{"優先度", assertCreatePriority},
		{"他の生徒の目標", assertCreateOthersGoal},
		{"複数の失敗", assertCreateMultipleErrors},
		{"存在しない単元", assertCreateUnknownUnit},
		{"長いタイトル", assertCreateLongTitle},
		{"長い内容とメモ", assertCreateLongText},
		{"解釈できない期限", assertCreateInvalidDueDate},
		{"関連付けの失敗で巻き戻す", assertCreateRollback},
		{"依存の失敗", assertCreateDependencyError},
		{"未ログイン", assertCreateUnauthenticated},
	} {
		// 失敗の報告先を、サブテストにする
		t.Run(tt.name, func(t *testing.T) {
			sub := *e
			sub.t = t
			tt.assert(t, &sub)
		})
	}
}

func assertCreate(t *testing.T, e *env) {
	second := e.newUnit()
	id := e.requireCreated(e.create(e.body(map[string]string{
		"unit_ids": fmt.Sprintf("[%d,%d]", e.unit, second), "memo": `"メモ"`,
		"status": "2", "estimated_time": "30", "completed_at": `"2026-01-01"`,
	})), 2)

	requireContains(t, e.show(id), fmt.Sprintf(`"goal_id":%d`, e.goalID),
		`"status":"not_started"`, `"priority":"normal"`, `"due_date":"2026/12/31"`,
		`"completed_at":null`, `"unit_name":"方程式"`)
}

func assertCreateWithoutUnits(t *testing.T, e *env) {
	e.requireCreated(e.create(e.body(map[string]string{"unit_ids": ""})), 0)
	e.requireCreated(e.create(e.body(map[string]string{"unit_ids": "[]"})), 0)
}

func assertCreateAllBlank(t *testing.T, e *env) {
	e.requireErrors(`{"draft_task":{"title":""}}`,
		"目標を入力してください", noTitle, "内容を入力してください",
		"優先度を入力してください", "期限を入力してください", goalNotOwned)
}

func assertCreateBadRequest(t *testing.T, e *env) {
	const missing = `{"errors":["必須パラメータ「draft_task」がありません"]}`
	for body, want := range map[string]string{
		`{}`:                missing,
		`{"draft_task":{}}`: missing,
		``:                  missing,
		`[1]`:               missing,
		`{"draft_task":`:    `{"errors":["リクエストの形式が正しくありません"]}`,
	} {
		w := e.create(body)
		requireStatus(t, w, http.StatusBadRequest)
		requireBody(t, w, want)
	}
}

func assertCreateLooseInput(t *testing.T, e *env) {
	goal := e.goal(e.userID)
	id := e.requireCreated(e.create(e.body(map[string]string{
		"goal_id": fmt.Sprintf(`"%d"`, goal), "priority": `"3"`,
		"unit_ids": fmt.Sprintf(`["","%d",null,false]`, e.unit),
	})), 1)
	requireContains(t, e.show(id), fmt.Sprintf(`"goal_id":%d`, goal), `"priority":"normal"`)

	e.requireCreated(e.create(e.body(map[string]string{"unit_ids": `"1"`})), 0)
}

func assertCreateDuplicatedUnits(t *testing.T, e *env) {
	e.requireErrors(e.body(map[string]string{
		"unit_ids": fmt.Sprintf("[%d,%d]", e.unit, e.unit),
	}), unitNotFound)
}

func assertCreatePriority(t *testing.T, e *env) {
	e.requireErrors(e.body(map[string]string{"priority": ""}), "優先度を入力してください")
	e.requireErrors(e.body(map[string]string{"priority": `""`}), "優先度を入力してください")
	for _, priority := range []string{"0", "9", `"normal"`} {
		e.requireErrors(e.body(map[string]string{"priority": priority}), "優先度は一覧にありません")
	}
}

func assertCreateOthersGoal(t *testing.T, e *env) {
	e.requireErrors(e.body(map[string]string{"goal_id": e.othersGoal()}), goalNotOwned)
}

func assertCreateMultipleErrors(t *testing.T, e *env) {
	e.requireErrors(e.body(map[string]string{
		"title": `""`, "goal_id": e.othersGoal(), "unit_ids": "[0]",
	}), noTitle, goalNotOwned, unitNotFound)
}

func assertCreateUnknownUnit(t *testing.T, e *env) {
	e.requireErrors(e.body(map[string]string{
		"unit_ids": fmt.Sprintf("[%d,0,-1,true]", e.unit),
	}), unitNotFound)
}

func assertCreateLongTitle(t *testing.T, e *env) {
	e.requireErrors(e.body(map[string]string{
		"title": `"` + strings.Repeat("あ", 101) + `"`,
	}), "タイトルは100文字以内で入力してください")
}

func assertCreateLongText(t *testing.T, e *env) {
	long := `"` + strings.Repeat("a", 10001) + `"`
	e.requireErrors(e.body(map[string]string{
		"title": `""`, "content": long, "memo": long, "priority": "9", "goal_id": e.othersGoal(),
	}), noTitle, "内容は10000文字以内で入力してください", "優先度は一覧にありません",
		"メモは10000文字以内で入力してください", goalNotOwned)
}

func assertCreateInvalidDueDate(t *testing.T, e *env) {
	e.requireErrors(e.body(map[string]string{
		"due_date": `"明日"`, "goal_id": e.othersGoal(), "unit_ids": "[0]",
	}), goalNotOwned, "期限は正しい日付を入力してください", unitNotFound)
}

func assertCreateRollback(t *testing.T, e *env) {
	before, _ := e.count()
	router := newRouter(newHandler(e.db, allUnits{}), &e.userID)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, draftTasksPath,
		strings.NewReader(e.body(map[string]string{"unit_ids": "[0]"}))))

	requireStatus(t, w, http.StatusInternalServerError)
	if after, _ := e.count(); after != before {
		t.Errorf("下書きタスク = %d件, want %d件", after, before)
	}
}

func assertCreateDependencyError(t *testing.T, e *env) {
	router := newRouter(newHandler(e.db, failingUnits{}), &e.userID)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, draftTasksPath,
		strings.NewReader(e.body(nil))))
	requireStatus(t, w, http.StatusInternalServerError)
}

func assertCreateUnauthenticated(t *testing.T, e *env) {
	nobody := uint(0)
	router := newRouter(newHandler(e.db, failingUnits{}), &nobody)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, draftTasksPath, nil))
	requireStatus(t, w, http.StatusUnauthorized)
}
