package handler_test

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/presentation"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/user"
)

const roleTeacher int32 = 2

// env は、実DB（テスト専用のトランザクション）と実物のUseCase・Repositoryで組んだルーターです。
type env struct {
	tx     *gorm.DB
	router *gin.Engine
	roles  map[int32]uint
	school uint
	grade  uint

	operator   uint // manage_other_teachers を持つ操作者（all_grades・版1）
	target     uint // 権限レコードのある更新対象（own_grade・false・版3）
	noPerm     uint // 権限レコードが無い教員
	targetPK   uint // target の teacher_permissions.id
	operatorPK uint // operator の teacher_permissions.id
}

// testAuth は、X-User-ID ヘッダーの値を current user にする、テスト用の認証Middlewareです。
// ヘッダーが無ければ401です。ロールは X-Role ヘッダー（既定は teacher）です。
func testAuth(c *gin.Context) {
	id, err := strconv.Atoi(c.GetHeader("X-User-ID"))
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)

		return
	}

	role := c.GetHeader("X-Role")
	if role == "" {
		role = "teacher"
	}

	user := currentuser.User{AccountID: uint(id), Role: role}
	c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
	c.Next()
}

// testRequireTeacher は、teacher 以外のロールを403にする、テスト用のMiddlewareです。
func testRequireTeacher(c *gin.Context) {
	if role, _ := currentuser.RoleFromContext(c.Request.Context()); role != "teacher" {
		c.AbortWithStatus(http.StatusForbidden)

		return
	}

	c.Next()
}

func newEnv(t *testing.T) *env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.TeacherPermissions)
	tx := testdb.Begin(t, db)
	e := &env{tx: tx, roles: map[int32]uint{}}

	e.roles[roleTeacher] = findOrInsertRole(t, tx, roleTeacher)
	sfx := testdb.Unique(t)
	prefecture := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + sfx})
	e.school = testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"name": "高校" + sfx, "prefecture_id": prefecture, "school_code": "S" + sfx,
	})
	e.grade = testdb.Insert(t, tx, testdb.Grades, map[string]any{
		"high_school_id": e.school, "year": 1,
	})

	e.operator = e.teacher(t, "操作者", "そうさ", map[string]any{"grade_id": e.grade})
	e.operatorPK = e.permission(t, e.operator, 1, true, 1)
	e.target = e.teacher(t, "対象", "たいしょう", nil)
	e.targetPK = e.permission(t, e.target, 0, false, 3)
	e.noPerm = e.teacher(t, "権限なし", "んなし", nil)

	e.router = newRouter(tx)

	return e
}

func newRouter(tx *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repo := gormrepo.NewTeacherPermissionRepository(tx, roleTeacher)
	users := contextadapter.NewUserDirectory(user.NewContext(tx, logger, nil, nil, ""))
	grades := contextadapter.NewGradeDirectory(masterdata.NewContext(tx, logger))
	guard := &service.TeacherPermissionUpdateGuard{}

	h := handler.NewTeacherPermissionHandler(
		usecase.NewListTeacherPermissionsUseCase(repo, users, grades),
		usecase.NewShowTeacherPermissionUseCase(repo, users),
		usecase.NewUpdateTeacherPermissionUseCase(repo, users, guard, gormtx.NewTransactionManager(tx)),
	)

	r := gin.New()
	r.Use(middleware.ErrorHandler(logger))
	presentation.RegisterRoutes(r.Group("/api/v1"), testAuth, testRequireTeacher, h)

	return r
}

func findOrInsertRole(t *testing.T, tx *gorm.DB, name int32) uint {
	t.Helper()

	var ids []uint
	if err := tx.Raw("SELECT id FROM user_roles WHERE name = ?", name).Scan(&ids).Error; err != nil {
		t.Fatalf("ロールの検索に失敗しました: %v", err)
	}
	if len(ids) > 0 {
		return ids[0]
	}

	return testdb.Insert(t, tx, testdb.UserRoles, map[string]any{"name": name})
}

func (e *env) teacher(t *testing.T, name, kana string, extra map[string]any) uint {
	t.Helper()

	sfx := testdb.Unique(t)
	row := map[string]any{
		"email": "u" + sfx + "@example.com", "encrypted_password": "hash", "jti": "jti-" + sfx,
		"user_role_id": e.roles[roleTeacher], "high_school_id": e.school, "name": name, "name_kana": kana,
	}
	for k, v := range extra {
		row[k] = v
	}

	return testdb.Insert(t, e.tx, testdb.Users, row)
}

func (e *env) permission(t *testing.T, userID uint, scope int, manage bool, version int) uint {
	t.Helper()

	return testdb.Insert(t, e.tx, testdb.TeacherPermissions, map[string]any{
		"user_id": userID, "grade_scope": scope, "manage_other_teachers": manage,
		"lock_version": version,
	})
}

// do は、userID で認証したリクエストを送ります。userID が0なら認証ヘッダーを付けません。
func (e *env) do(method, path string, userID uint, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if userID != 0 {
		req.Header.Set("X-User-ID", strconv.Itoa(int(userID)))
	}

	rec := httptest.NewRecorder()
	e.router.ServeHTTP(rec, req)

	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("レスポンスを読めません: %v: %s", err, rec.Body.String())
	}

	return m
}

func (e *env) list(t *testing.T, query string) map[string]any {
	t.Helper()

	rec := e.do(http.MethodGet, "/api/v1/teacher/permissions"+query, e.operator, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s = %d, want 200: %s", query, rec.Code, rec.Body.String())
	}

	return decode(t, rec)
}

func TestList(t *testing.T) {
	e := newEnv(t)

	t.Run("per_pageは既定20で上限100", func(t *testing.T) {
		for query, want := range map[string]float64{
			"": 20, "?per_page=0": 20, "?per_page=abc": 20, "?per_page=-3": 20,
			"?per_page=500": 100, "?per_page=5": 5,
		} {
			meta := e.list(t, query)["meta"].(map[string]any)
			if meta["per_page"] != want {
				t.Errorf("%q: per_page = %v, want %v", query, meta["per_page"], want)
			}
		}
	})

	t.Run("teachersにだけlock_versionを含む", func(t *testing.T) {
		body := e.list(t, "")

		for _, item := range body["teachers"].([]any) {
			tp := item.(map[string]any)["teacher_permission"]
			if m, ok := tp.(map[string]any); ok {
				if _, has := m["lock_version"]; !has {
					t.Errorf("teachers の teacher_permission に lock_version が無い: %v", m)
				}
			}
		}

		current := body["current_user"].(map[string]any)["teacher_permission"].(map[string]any)
		if _, has := current["lock_version"]; has || current["grade_scope"] != "all_grades" {
			t.Errorf("current_user.teacher_permission = %v, want lock_version なし・all_grades", current)
		}
	})

	t.Run("権限レコードの無い教員はnull", func(t *testing.T) {
		body := e.list(t, "")

		found := false
		for _, item := range body["teachers"].([]any) {
			m := item.(map[string]any)
			if m["id"] == float64(e.noPerm) {
				found = true
				if m["teacher_permission"] != nil {
					t.Errorf("teacher_permission = %v, want null", m["teacher_permission"])
				}
			}
		}
		if !found {
			t.Errorf("権限レコードの無い教員 %d が一覧に無い", e.noPerm)
		}
	})

	t.Run("current_userに氏名とgradeが入り、invitation_statusはpending", func(t *testing.T) {
		cu := e.list(t, "")["current_user"].(map[string]any)
		grade := cu["grade"].(map[string]any)

		if cu["name"] != "操作者" || cu["invitation_status"] != "pending" ||
			grade["id"] != float64(e.grade) || grade["year"] != float64(1) || grade["display_name"] == "" {
			t.Errorf("current_user = %v", cu)
		}
	})
}

func TestShow(t *testing.T) {
	e := newEnv(t)

	t.Run("idが不正なら404", func(t *testing.T) {
		for _, id := range []string{"abc", "0", "-1", "1.5"} {
			rec := e.do(http.MethodGet, "/api/v1/teacher/permissions/"+id, e.operator, "")
			if rec.Code != 404 {
				t.Errorf("id=%s: status = %d, want 404", id, rec.Code)
			}
		}
	})

	t.Run("対象が存在すれば200", func(t *testing.T) {
		path := "/api/v1/teacher/permissions/" + strconv.Itoa(int(e.target))
		rec := e.do(http.MethodGet, path, e.operator, "")
		body := decode(t, rec)
		tp, _ := body["teacher_permission"].(map[string]any)

		if rec.Code != http.StatusOK || body["id"] != float64(e.target) || body["name"] != "対象" ||
			tp["grade_scope"] != "own_grade" || tp["lock_version"] != float64(3) {
			t.Errorf("GET = %d, %v", rec.Code, body)
		}
	})

	t.Run("存在しない教員は404", func(t *testing.T) {
		rec := e.do(http.MethodGet, "/api/v1/teacher/permissions/9999999", e.operator, "")
		if rec.Code != 404 {
			t.Errorf("status = %d, want 404", rec.Code)
		}
	})
}

func TestRoutes(t *testing.T) {
	e := newEnv(t)

	t.Run("認証とロール確認を経由する", func(t *testing.T) {
		path := "/api/v1/teacher/permissions"

		if rec := e.do(http.MethodGet, path, 0, ""); rec.Code != http.StatusUnauthorized {
			t.Errorf("未認証: status = %d, want 401", rec.Code)
		}

		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-User-ID", strconv.Itoa(int(e.operator)))
		req.Header.Set("X-Role", "student")
		rec := httptest.NewRecorder()
		e.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("teacher以外: status = %d, want 403", rec.Code)
		}

		if rec := e.do(http.MethodGet, path, e.operator, ""); rec.Code != http.StatusOK {
			t.Errorf("teacher: status = %d, want 200", rec.Code)
		}
	})
}

// patch は、操作者 userID から教員 target の権限を更新するリクエストを送ります。
func (e *env) patch(userID, target uint, body string) *httptest.ResponseRecorder {
	path := "/api/v1/teacher/permissions/" + strconv.Itoa(int(target))

	return e.do(http.MethodPatch, path, userID, body)
}

// wantErrors は、レスポンスが status で、errors の先頭が message であることを確かめます。
func wantErrors(t *testing.T, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()

	var body struct {
		Errors []string `json:"errors"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("レスポンスを読めません: %v: %s", err, rec.Body.String())
	}

	if rec.Code != status || len(body.Errors) == 0 || (message != "" && body.Errors[0] != message) {
		t.Errorf("status = %d, errors = %v, want %d, %q", rec.Code, body.Errors, status, message)
	}
}

// row は teacher_permissions の行の、検証する列です。
type row struct {
	GradeScope          int
	ManageOtherTeachers bool
	LockVersion         int
}

func (e *env) row(t *testing.T, id uint) row {
	t.Helper()

	var r row
	err := e.tx.Raw("SELECT grade_scope, manage_other_teachers, lock_version"+
		" FROM teacher_permissions WHERE id = ?", id).Scan(&r).Error
	if err != nil {
		t.Fatalf("teacher_permissionsの取得に失敗しました: %v", err)
	}

	return r
}

const validBody = `{"teacher_permission":{"grade_scope":"all_grades",` +
	`"manage_other_teachers":true,"lock_version":3}}`

func TestUpdate(t *testing.T) {
	e := newEnv(t)

	t.Run("正しい入力は200とメッセージ", func(t *testing.T) {
		rec := e.patch(e.operator, e.target, validBody)

		if body := decode(t, rec); rec.Code != http.StatusOK || body["message"] != "権限更新に成功しました" {
			t.Errorf("PATCH = %d, %v", rec.Code, body)
		}
		want := row{GradeScope: 1, ManageOtherTeachers: true, LockVersion: 4}
		if got := e.row(t, e.targetPK); got != want {
			t.Errorf("row = %+v, want {1 true 4}", got)
		}
	})

	t.Run("競合は409", func(t *testing.T) {
		rec := e.patch(e.operator, e.target, validBody)

		wantErrors(t, rec, http.StatusConflict, "他のユーザーによってデータが更新されています。再読み込みしてください")
	})

	t.Run("teacher_permissionキーが無ければ400", func(t *testing.T) {
		for _, body := range []string{
			`{}`, ``, `[1]`, `"x"`, `123`,
			// teacher_permission があっても、許可するキーが1つも無ければ、Rails の params.expect と同じく400
			`{"teacher_permission":{}}`, `{"teacher_permission":"x"}`, `{"teacher_permission":[]}`,
			`{"teacher_permission":null}`, `{"teacher_permission":{"foo":1}}`,
		} {
			wantErrors(t, e.patch(e.operator, e.target, body), http.StatusBadRequest,
				"必須パラメータ「teacher_permission」がありません")
		}
	})

	t.Run("grade_scope未送信は422", func(t *testing.T) {
		body := `{"teacher_permission":{"manage_other_teachers":true,"lock_version":4}}`

		wantErrors(t, e.patch(e.operator, e.target, body), http.StatusUnprocessableEntity, "")
	})

	t.Run("manage_other_teachers未送信は422", func(t *testing.T) {
		body := `{"teacher_permission":{"grade_scope":"own_grade","lock_version":4}}`

		wantErrors(t, e.patch(e.operator, e.target, body), http.StatusUnprocessableEntity, "")
	})

	t.Run("lock_version未送信は422", func(t *testing.T) {
		body := `{"teacher_permission":{"grade_scope":"own_grade","manage_other_teachers":false}}`

		wantErrors(t, e.patch(e.operator, e.target, body), http.StatusUnprocessableEntity,
			"lock_versionは必須です")
		if got := e.row(t, e.targetPK); got.LockVersion != 4 {
			t.Errorf("lock_version = %d, want unchanged 4", got.LockVersion)
		}
	})
}

// TestUpdate_inputOrder は、本文の形の誤りが、Rails現行と同じ位置で返ることを確かめます。
// 対象の不在（404）・権限不足（403）が先で、キーの欠落（400）は lock_version の確認の位置、
// 項目の誤り（422）は自己更新・最後の教員の判定の後です。JSON構文エラーだけは最初に400です。
func TestUpdate_inputOrder(t *testing.T) {
	e := newEnv(t)
	const notFound = 9999999

	t.Run("対象が無ければ、本文が不正でも404", func(t *testing.T) {
		for _, body := range []string{
			`{}`, `[1]`, `{"teacher_permission":{"grade_scope":"x","manage_other_teachers":false}}`,
			`{"teacher_permission":{"grade_scope":"own_grade","manage_other_teachers":false,` +
				`"lock_version":"abc"}}`,
		} {
			wantErrors(t, e.patch(e.operator, notFound, body), http.StatusNotFound, "ユーザーが見つかりません")
		}
	})

	t.Run("権限が無ければ、本文が不正でも403", func(t *testing.T) {
		for _, body := range []string{`{}`, `{"teacher_permission":{"lock_version":1}}`} {
			wantErrors(t, e.patch(e.noPerm, e.target, body), http.StatusForbidden,
				"他教員を編集する権限がありません")
		}
	})

	t.Run("自己更新は、grade_scopeの誤りより先に422", func(t *testing.T) {
		for _, body := range []string{
			`{"teacher_permission":{"manage_other_teachers":false,"lock_version":1}}`,
			`{"teacher_permission":{"grade_scope":"x","manage_other_teachers":false,"lock_version":1}}`,
		} {
			wantErrors(t, e.patch(e.operator, e.operator, body),
				http.StatusUnprocessableEntity, "自分自身は更新できません")
		}
	})

	t.Run("対象が正しければ、キーの欠落は400・項目の誤りは422", func(t *testing.T) {
		wantErrors(t, e.patch(e.operator, e.target, `{}`), http.StatusBadRequest,
			"必須パラメータ「teacher_permission」がありません")
		wantErrors(t, e.patch(e.operator, e.target,
			`{"teacher_permission":{"manage_other_teachers":false,"lock_version":4}}`),
			http.StatusUnprocessableEntity, "")
	})

	t.Run("許可するキーが1つでもあれば400にならない（値がnullでも）", func(t *testing.T) {
		// Rails の params.expect は、lock_version だけ・値が null のキーだけでも通し、その後の検証で422にする
		for _, body := range []string{
			`{"teacher_permission":{"lock_version":4}}`, `{"teacher_permission":{"grade_scope":null}}`,
		} {
			wantErrors(t, e.patch(e.operator, e.target, body), http.StatusUnprocessableEntity, "")
		}
	})

	t.Run("JSON構文エラーは、対象が無くても最初に400", func(t *testing.T) {
		for _, body := range []string{`{`, `{"teacher_permission":{}} xyz`} {
			wantErrors(t, e.patch(e.operator, notFound, body), http.StatusBadRequest,
				"リクエストの形式が正しくありません")
		}
	})
}

// TestUpdate_malformedBody は、形式が不正な本文が、内部の文言を出さずに返ることを確かめます。
func TestUpdate_malformedBody(t *testing.T) {
	e := newEnv(t)

	t.Run("JSONとして読めない本文は400で、内部の文言を出さない", func(t *testing.T) {
		for _, body := range []string{`{`, `not json`, `{"teacher_permission":`} {
			rec := e.patch(e.operator, e.target, body)

			wantErrors(t, rec, http.StatusBadRequest, "リクエストの形式が正しくありません")
			if strings.Contains(rec.Body.String(), "unexpected") {
				t.Errorf("body = %s, 内部の文言が出ている", rec.Body.String())
			}
		}
	})

	t.Run("grade_scope・manage_other_teachersの型違いは、キー名つきの422", func(t *testing.T) {
		body := `{"teacher_permission":{"grade_scope":1,"manage_other_teachers":"yes","lock_version":4}}`
		rec := e.patch(e.operator, e.target, body)

		wantErrors(t, rec, http.StatusUnprocessableEntity, "")
		for _, want := range []string{
			`"field":"grade_scope","message":"grade_scopeの形式が正しくありません"`,
			`"field":"manage_other_teachers","message":"manage_other_teachersの形式が正しくありません"`,
		} {
			if !strings.Contains(rec.Body.String(), want) {
				t.Errorf("body = %s, want %s", rec.Body.String(), want)
			}
		}
	})

	t.Run("型が違う値は422で、内部の型名を出さない", func(t *testing.T) {
		body := `{"teacher_permission":{"grade_scope":"own_grade",` +
			`"manage_other_teachers":false,"lock_version":"abc"}}`
		rec := e.patch(e.operator, e.target, body)

		wantErrors(t, rec, http.StatusUnprocessableEntity, "")
		const want = `"field":"lock_version","message":"lock_versionの形式が正しくありません"`
		if !strings.Contains(rec.Body.String(), want) ||
			strings.Contains(rec.Body.String(), "Go struct") {
			t.Errorf("body = %s, want lock_versionの形式エラーのみ(内部の型名なし)", rec.Body.String())
		}
	})
}

func TestUpdate_rules(t *testing.T) {
	e := newEnv(t)
	body := `{"teacher_permission":{"grade_scope":"own_grade",` +
		`"manage_other_teachers":false,"lock_version":1}}`

	t.Run("自己更新は422", func(t *testing.T) {
		wantErrors(t, e.patch(e.operator, e.operator, body),
			http.StatusUnprocessableEntity, "自分自身は更新できません")
	})

	t.Run("権限の無い操作者は403", func(t *testing.T) {
		wantErrors(t, e.patch(e.noPerm, e.target, body), http.StatusForbidden, "他教員を編集する権限がありません")
	})

	t.Run("存在しない教員は権限の有無によらず404", func(t *testing.T) {
		for _, op := range []uint{e.operator, e.noPerm} {
			wantErrors(t, e.patch(op, 9999999, body), http.StatusNotFound, "ユーザーが見つかりません")
		}
	})

	t.Run("idが不正なら404", func(t *testing.T) {
		rec := e.do(http.MethodPatch, "/api/v1/teacher/permissions/abc", e.operator, body)

		wantErrors(t, rec, http.StatusNotFound, "ユーザーが見つかりません")
	})

	t.Run("不正なgrade_scopeは422", func(t *testing.T) {
		bad := `{"teacher_permission":{"grade_scope":"x","manage_other_teachers":false,"lock_version":3}}`

		wantErrors(t, e.patch(e.operator, e.target, bad),
			http.StatusUnprocessableEntity, "grade_scopeが不正です")
	})
}

// staleBody は、行の版（target は3）と一致しない版を送るボディです。
const staleBody = `{"teacher_permission":{"grade_scope":"all_grades",` +
	`"manage_other_teachers":true,"lock_version":99}}`

func TestUpdate_staleVersion(t *testing.T) {
	t.Run("版が古くても自己更新は422が先に返る", func(t *testing.T) {
		e := newEnv(t)

		rec := e.patch(e.operator, e.operator, staleBody)

		wantErrors(t, rec, http.StatusUnprocessableEntity, "自分自身は更新できません")
		if got := e.row(t, e.operatorPK); got.LockVersion != 1 {
			t.Errorf("lock_version = %d, want unchanged 1", got.LockVersion)
		}
	})

	t.Run("保護ルールに当たらない古い版は409", func(t *testing.T) {
		e := newEnv(t)

		wantErrors(t, e.patch(e.operator, e.target, staleBody), http.StatusConflict, "")
	})
}

// patchWithVersion は、grade_scope を all_grades、manage_other_teachers を true にして、
// version を lock_version に送ります。
func (e *env) patchWithVersion(target uint, version any) *httptest.ResponseRecorder {
	body := fmt.Sprintf(`{"teacher_permission":{"grade_scope":"all_grades",`+
		`"manage_other_teachers":true,"lock_version":%v}}`, version)

	return e.patch(e.operator, target, body)
}

func TestUpdate_roundTrip(t *testing.T) {
	t.Run("詳細で取得したlock_versionをそのまま送ると更新できる", func(t *testing.T) {
		e := newEnv(t)
		path := "/api/v1/teacher/permissions/" + strconv.Itoa(int(e.target))
		detail := decode(t, e.do(http.MethodGet, path, e.operator, ""))
		version := detail["teacher_permission"].(map[string]any)["lock_version"]

		if rec := e.patchWithVersion(e.target, version); rec.Code != http.StatusOK {
			t.Fatalf("PATCH = %d, want 200: %s", rec.Code, rec.Body.String())
		}
		// 同じ版でもう一度送ると、版が進んでいるため競合になる
		if rec := e.patchWithVersion(e.target, version); rec.Code != http.StatusConflict {
			t.Errorf("2回目の PATCH = %d, want 409", rec.Code)
		}
	})

	t.Run("一覧で取得したlock_versionをそのまま送ると更新できる", func(t *testing.T) {
		e := newEnv(t)

		var version any
		for _, item := range e.list(t, "")["teachers"].([]any) {
			if m := item.(map[string]any); m["id"] == float64(e.target) {
				version = m["teacher_permission"].(map[string]any)["lock_version"]
			}
		}

		if rec := e.patchWithVersion(e.target, version); rec.Code != http.StatusOK {
			t.Errorf("PATCH = %d, want 200: %s", rec.Code, rec.Body.String())
		}
	})
}
