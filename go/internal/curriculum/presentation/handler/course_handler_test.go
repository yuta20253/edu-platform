package handler_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
	"github.com/yuta20253/edu-platform/go/internal/curriculum/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

const listPath = "/api/v1/student/courses"

func newRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.GET(listPath, handler.NewCourseHandler(application.NewService(db)).ListCourses)

	return router
}

func setupTx(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Subjects, testdb.Courses, testdb.Units)

	return testdb.Begin(t, db)
}

// courseFixture は、数学のコース1件と単元1件を持つデータです。日時は UTC の 2026-01-01 0時です。
type courseFixture struct {
	router                *gin.Engine
	subject, course, unit uint
}

func newCourseFixture(t *testing.T) courseFixture {
	t.Helper()

	tx := setupTx(t)
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	f := courseFixture{router: newRouter(tx)}
	f.subject = testdb.Insert(t, tx, testdb.Subjects, map[string]any{"name": "数学"})
	f.course = testdb.Insert(t, tx, testdb.Courses, map[string]any{
		"subject_id": f.subject, "level_number": 2, "level_name": "標準",
		"created_at": at, "updated_at": at.Add(1234 * time.Millisecond),
	})
	f.unit = testdb.Insert(t, tx, testdb.Units, map[string]any{
		"course_id": f.course, "unit_name": "方程式", "created_at": at, "updated_at": at,
		"deleted_at": time.Date(2026, 1, 1, 15, 30, 0, 0, time.UTC),
	})

	return f
}

func get(router *gin.Engine, target string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))

	return w
}

// list は、200 の最上位が配列の本文を返します。
func list(t *testing.T, router *gin.Engine, target string) []map[string]any {
	t.Helper()

	w := get(router, target)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}
	var body []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("本文が配列ではありません: %v（%s）", err, w.Body.String())
	}

	return body
}

// first は、1件目のコースと、その1件目の単元を返します。
func (f courseFixture) first(t *testing.T) (map[string]any, map[string]any) {
	t.Helper()

	body := list(t, f.router, listPath)
	if len(body) != 1 {
		t.Fatalf("body = %v, want 1件", body)
	}
	units, ok := body[0]["units"].([]any)
	if !ok || len(units) != 1 {
		t.Fatalf("units = %v, want 1件", body[0]["units"])
	}
	unit, ok := units[0].(map[string]any)
	if !ok {
		t.Fatalf("単元がオブジェクトではありません: %v", units[0])
	}

	return body[0], unit
}

func assertKeys(t *testing.T, got map[string]any, want ...string) {
	t.Helper()

	for _, key := range want {
		if _, ok := got[key]; !ok {
			t.Errorf("%v に %s がありません", got, key)
		}
	}
}

func TestListCourses(t *testing.T) {
	t.Run("最上位が配列で200が返ること", testArray)
	t.Run("deleted_at・created_at・updated_atが含まれること", testCourseTimestamps)
	t.Run("単元にも同3項目が含まれること", testUnitTimestamps)
	t.Run("metaを返さないこと", testNoMeta)
	t.Run("科目の情報を含まないこと", testNoSubject)
	t.Run("subjectが未指定でも成功すること", testWithoutSubject)
	t.Run("存在しない科目名で空配列が返ること", testUnknownSubject)
	t.Run("日時が日本時間・小数3桁（2026-01-01T09:00:00.000+09:00の形）で返り、"+
		"deleted_atが無ければnullになること", testTimeFormat)
	t.Run("日時が日本時間の小数3桁で返る", testUnitTimeFormat)
	t.Run("current userを取得しないこと（取得できない状態でも動作すること）", testWithoutCurrentUser)
	t.Run("検索が失敗した場合に500と{errors: [...]}が返ること", testSearchFailure)
}

func testArray(t *testing.T) {
	f := newCourseFixture(t)
	course, unit := f.first(t)

	if course["id"] != float64(f.course) || course["subject_id"] != float64(f.subject) ||
		course["level_number"] != float64(2) || course["level_name"] != "標準" ||
		course["description"] != nil {
		t.Errorf("course = %v", course)
	}
	assertKeys(t, course, "description")
	if unit["id"] != float64(f.unit) || unit["course_id"] != float64(f.course) ||
		unit["unit_name"] != "方程式" {
		t.Errorf("unit = %v", unit)
	}
}

func testCourseTimestamps(t *testing.T) {
	course, _ := newCourseFixture(t).first(t)

	assertKeys(t, course, "deleted_at", "created_at", "updated_at")
}

func testUnitTimestamps(t *testing.T) {
	_, unit := newCourseFixture(t).first(t)

	assertKeys(t, unit, "deleted_at", "created_at", "updated_at")
}

func testNoMeta(t *testing.T) {
	f := newCourseFixture(t)
	w := get(f.router, listPath)

	var body any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("本文を読めません: %v", err)
	}
	if _, ok := body.([]any); !ok {
		t.Errorf("body = %s, want meta を持たない配列", w.Body.String())
	}
	course, _ := f.first(t)
	if _, ok := course["meta"]; ok {
		t.Errorf("course = %v, want meta なし", course)
	}
}

func testNoSubject(t *testing.T) {
	course, _ := newCourseFixture(t).first(t)

	// id・subject_id・level_number・level_name・description・日時3つ・units
	if _, ok := course["subject"]; ok || len(course) != 9 {
		t.Errorf("course = %v, want 科目の情報なしの9項目", course)
	}
}

func testWithoutSubject(t *testing.T) {
	f := newCourseFixture(t)

	for _, target := range []string{listPath, listPath + "?subject=",
		listPath + "?subject=" + url.QueryEscape("数学")} {
		if body := list(t, f.router, target); len(body) != 1 {
			t.Errorf("%s: body = %v, want 1件", target, body)
		}
	}
}

func testUnknownSubject(t *testing.T) {
	f := newCourseFixture(t)
	w := get(f.router, listPath+"?subject="+url.QueryEscape("存在しない"))

	if w.Code != http.StatusOK || w.Body.String() != "[]" {
		t.Errorf("status = %d, body = %s, want 200, []", w.Code, w.Body.String())
	}
}

func testTimeFormat(t *testing.T) {
	course, _ := newCourseFixture(t).first(t)

	if course["created_at"] != "2026-01-01T09:00:00.000+09:00" ||
		course["updated_at"] != "2026-01-01T09:00:01.234+09:00" || course["deleted_at"] != nil {
		t.Errorf("course = %v", course)
	}
}

func testUnitTimeFormat(t *testing.T) {
	_, unit := newCourseFixture(t).first(t)

	// 日本時間では日付が変わる
	if unit["created_at"] != "2026-01-01T09:00:00.000+09:00" ||
		unit["deleted_at"] != "2026-01-02T00:30:00.000+09:00" {
		t.Errorf("unit = %v", unit)
	}
}

func testWithoutCurrentUser(t *testing.T) {
	f := newCourseFixture(t)

	// 認証ミドルウェアを通さないため、current user は取得できない
	if body := list(t, f.router, listPath); len(body) != 1 {
		t.Errorf("body = %v, want 1件", body)
	}
}

func testSearchFailure(t *testing.T) {
	db := testdb.Open(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("接続の取得に失敗しました: %v", err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}

	w := get(newRouter(db), listPath)

	const want = `{"errors":["internal server error"]}`
	if w.Code != http.StatusInternalServerError || w.Body.String() != want {
		t.Errorf("status = %d, body = %s, want 500, %s", w.Code, w.Body.String(), want)
	}
}
