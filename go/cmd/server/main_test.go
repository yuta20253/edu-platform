package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/config"
	"github.com/yuta20253/edu-platform/go/internal/shared/password"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/user"
)

func TestNewLogger(t *testing.T) {
	tests := []struct {
		name      string
		appEnv    string
		logLevel  string
		wantJSON  bool
		wantDebug bool
		wantErr   bool
	}{
		{name: "productionはJSON形式", appEnv: "production", logLevel: "info", wantJSON: true},
		{name: "production以外はText形式", appEnv: "development", logLevel: "info"},
		{name: "APP_ENVが空でもText形式", appEnv: "", logLevel: "info"},
		{name: "debugを指定するとDebugが出力される", appEnv: "development", logLevel: "debug",
			wantDebug: true},
		{name: "LOG_LEVELが空ならInfoになる", appEnv: "development", logLevel: ""},
		{name: "LOG_LEVELが不正だとエラーになる", appEnv: "development", logLevel: "loud", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer

			logger, err := newLogger(&config.Config{AppEnv: tt.appEnv, LogLevel: tt.logLevel}, &buf)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("newLogger() error = nil, want error")
				}

				return
			}

			if err != nil {
				t.Fatalf("newLogger() error = %v, want nil", err)
			}

			logger.DebugContext(context.Background(), "debug message")
			logger.InfoContext(context.Background(), "info message")

			out := buf.String()

			if got := strings.HasPrefix(out, "{"); got != tt.wantJSON {
				t.Errorf("JSON形式 = %v, want %v (out=%q)", got, tt.wantJSON, out)
			}

			if got := strings.Contains(out, "debug message"); got != tt.wantDebug {
				t.Errorf("Debug出力 = %v, want %v", got, tt.wantDebug)
			}

			if !strings.Contains(out, "info message") {
				t.Errorf("Info出力がありません: %q", out)
			}
		})
	}
}

func TestBuildDSN(t *testing.T) {
	cfg := &config.Config{
		DBHost: "db", DBPort: 3306, DBUser: "root", DBPassword: "p@ss:w/rd", DBName: "myapp",
	}

	want := "root:p@ss:w/rd@tcp(db:3306)/myapp?parseTime=true&charset=utf8mb4&loc=UTC"
	if got := buildDSN(cfg); got != want {
		t.Errorf("buildDSN() = %q, want %q", got, want)
	}
}

// newOfflineRouter は、DBに接続せずに組み立てたルーターを返します。
// 組み立てとルート登録はDBを使わないため、dbにnilを渡します。
func newOfflineRouter(t *testing.T, logger *slog.Logger) *gin.Engine {
	t.Helper()

	gin.SetMode(gin.TestMode)
	t.Chdir("../..")

	a, err := setup(testConfig(""), logger, nil)
	if err != nil {
		t.Fatalf("setup() error = %v", err)
	}

	return newRouter(logger, a)
}

func TestNewRouter_AccessLog(t *testing.T) {
	var buf bytes.Buffer

	router := newOfflineRouter(t, slog.New(slog.NewTextHandler(&buf, nil)))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
	}

	if !strings.Contains(buf.String(), "msg=request") {
		t.Errorf("アクセスログが出力されていません: %q", buf.String())
	}
}

func TestConnectDB(t *testing.T) {
	testDSN := testdb.RequireDSN(t)

	tests := []struct {
		name    string
		dsn     string
		wantErr bool
	}{
		{name: "接続してPingに成功する", dsn: testDSN},
		{name: "接続できないとエラーになる",
			dsn: "root:password@tcp(127.0.0.1:1)/myapp_test?parseTime=true", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, err := connectDB(tt.dsn)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("connectDB() error = nil, want error")
				}

				return
			}

			if err != nil {
				t.Fatalf("connectDB() error = %v, want nil", err)
			}

			if db == nil {
				t.Fatalf("connectDB() = nil, want *gorm.DB")
			}
		})
	}
}

func openWithGormLogger(t *testing.T, buf *bytes.Buffer) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(gormmysql.Open(testdb.RequireDSN(t)), &gorm.Config{Logger: gormLogger(buf)})
	if err != nil {
		t.Fatalf("gorm.Open() error = %v", err)
	}

	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})

	return db
}

// assertUniqueViolationNotLogged は、一意制約違反のエラー文に含まれる値がログに出ないことを確かめます。
func assertUniqueViolationNotLogged(t *testing.T, email string) {
	t.Helper()

	var buf bytes.Buffer

	db := openWithGormLogger(t, &buf)

	const table = "tmp_gormlogger_unique"

	if err := db.Exec("CREATE TABLE " + table +
		" (email VARCHAR(255) NOT NULL, UNIQUE KEY uq_email (email))").Error; err != nil {
		t.Fatalf("CREATE TABLE error = %v", err)
	}

	t.Cleanup(func() { _ = db.Exec("DROP TABLE IF EXISTS " + table).Error })

	insert := "INSERT INTO " + table + " (email) VALUES (?)"

	if err := db.Exec(insert, email).Error; err != nil {
		t.Fatalf("1回目のExec() error = %v", err)
	}

	var mysqlErr *mysql.MySQLError

	err := db.Exec(insert, email).Error
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1062 {
		t.Fatalf("2回目のExec() error = %v, want 一意制約違反(1062)", err)
	}

	if out := buf.String(); out != "" {
		t.Errorf("一意制約違反がログに出ています: %q", out)
	}

	// LogMode(Debug が呼ぶ)を通した後も、一意制約違反は出力されない
	if err := db.Debug().Exec(insert, email).Error; err == nil {
		t.Fatalf("Debug()のExec() error = nil, want error")
	}

	if out := buf.String(); out != "" {
		t.Errorf("LogMode後に一意制約違反がログに出ています: %q", out)
	}
}

// assertSlowQueryLogged は、スロークエリのSQLが値を伏せてログに出ることを確かめます。
func assertSlowQueryLogged(t *testing.T) {
	t.Helper()

	var buf bytes.Buffer

	db := openWithGormLogger(t, &buf)

	if err := db.Exec("SELECT SLEEP(?)", 0.3).Error; err != nil {
		t.Fatalf("Exec() error = %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "SLOW SQL") || !strings.Contains(out, "SELECT SLEEP(") {
		t.Errorf("スロークエリが出ていません: %q", out)
	}

	if strings.Contains(out, "SLEEP(0.3)") {
		t.Errorf("ログに値が出ています: %q", out)
	}
}

// assertNoANSIEscape は、エラーのログに色の制御文字（ANSIエスケープ）が含まれないことを確かめます。
func assertNoANSIEscape(t *testing.T) {
	t.Helper()

	var buf bytes.Buffer

	db := openWithGormLogger(t, &buf)

	err := db.Exec("INSERT INTO users (no_such_column) VALUES (?)", "a@example.com").Error
	if err == nil {
		t.Fatalf("Exec() error = nil, want error")
	}

	out := buf.String()
	if out == "" {
		t.Fatalf("エラーのSQLがログに出ていません")
	}

	if strings.Contains(out, "\x1b[") {
		t.Errorf("ログに色の制御文字が含まれています: %q", out)
	}
}

func TestGormLogger(t *testing.T) {
	const (
		email = "secret-user@example.com"
		hash  = "$2a$12$secretpasswordhashvalue"
	)

	t.Run("SQLのログに値が出ず見つからない行のエラーも出ない", func(t *testing.T) {
		var buf bytes.Buffer

		db := openWithGormLogger(t, &buf)

		var row map[string]any

		err := db.Table("information_schema.tables").Where("table_name = ?", email).Take(&row).Error
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			t.Fatalf("Take() error = %v, want %v", err, gorm.ErrRecordNotFound)
		}

		if buf.Len() != 0 {
			t.Errorf("見つからないだけでログが出ています: %q", buf.String())
		}

		err = db.Exec("INSERT INTO users (no_such_column, no_such_hash) VALUES (?, ?)",
			email, hash).Error
		if err == nil {
			t.Fatalf("Exec() error = nil, want error")
		}

		out := buf.String()
		if !strings.Contains(out, "INSERT INTO users") {
			t.Errorf("エラーのSQLが出ていません: %q", out)
		}

		for _, secret := range []string{email, hash} {
			if strings.Contains(out, secret) {
				t.Errorf("ログに値 %q が出ています: %q", secret, out)
			}
		}
	})

	t.Run("ログに色の制御文字（ANSIエスケープ）が含まれない", assertNoANSIEscape)

	t.Run("一意制約違反のエラー文に含まれる値がログに出ない",
		func(t *testing.T) { assertUniqueViolationNotLogged(t, email) })

	t.Run("スロークエリのSQLは値を伏せてログに出る", assertSlowQueryLogged)
}

func TestUnimplementedDependencies(t *testing.T) {
	_, err := unimplementedSchoolCodeReader{}.FindSchoolCode(t.Context(), 1)
	if !errors.Is(err, errNotImplemented) {
		t.Errorf("FindSchoolCode() error = %v, want %v", err, errNotImplemented)
	}
}

func TestNewJobHandlers(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	// ハンドラの登録のみを確認するため、DBに接続しない（payloadの解析はDBより前に行われる）
	cfg := &config.Config{FrontendURL: "http://front"}
	handlers := newJobHandlers(newUserContext(nil, logger, cfg, &tokenIssuer{}))

	if len(handlers) != 1 {
		t.Fatalf("len(handlers) = %d, want 1", len(handlers))
	}

	handler, ok := handlers["user_invitation_email"]
	if !ok || handler == nil {
		t.Fatalf("handlers[%q] が登録されていません", user.InvitationEmailJobType)
	}

	// user の招待メール送信ハンドラであれば、payload の解析に失敗した時点でエラーを返す
	for _, payload := range []string{`{`, `{"user_id":0}`} {
		if err := handler(t.Context(), []byte(payload)); err == nil {
			t.Errorf("handler(%s) error = nil, want error", payload)
		}
	}
}

func TestSignalContext(t *testing.T) {
	tests := []struct {
		name string
		sig  syscall.Signal
	}{
		{name: "SIGINTで取り消される", sig: syscall.SIGINT},
		{name: "SIGTERMで取り消される", sig: syscall.SIGTERM},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, stop := signalContext(context.Background())
			defer stop()

			if err := ctx.Err(); err != nil {
				t.Fatalf("シグナルの前に取り消されています: %v", err)
			}

			if err := syscall.Kill(os.Getpid(), tt.sig); err != nil {
				t.Fatalf("シグナルの送信に失敗しました: %v", err)
			}

			select {
			case <-ctx.Done():
			case <-time.After(5 * time.Second):
				t.Fatalf("%v を受けても ctx が取り消されませんでした", tt.sig)
			}
		})
	}
}

func TestStopOnDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	var calls atomic.Int32

	done := stopOnDone(ctx, func() { calls.Add(1) })

	select {
	case <-done:
		t.Fatalf("ctx が取り消される前に stop が呼ばれました")
	case <-time.After(50 * time.Millisecond):
	}

	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("ctx が取り消されても stop が呼ばれませんでした")
	}

	if got := calls.Load(); got != 1 {
		t.Errorf("stop の呼び出し回数 = %d, want 1", got)
	}
}

func TestStopOnDone_WithSignal(t *testing.T) {
	ctx, stop := signalContext(context.Background())
	defer stop()

	var stopped atomic.Bool

	done := stopOnDone(ctx, func() {
		stop()
		stopped.Store(true)
	})

	// 1回目のシグナルで ctx が取り消され、シグナルの登録が外れる（既定の動作に戻る）
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatalf("シグナルの送信に失敗しました: %v", err)
	}

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("シグナルを受けても stop が呼ばれませんでした")
	}

	if !stopped.Load() || ctx.Err() == nil {
		t.Errorf("stop の呼び出し = %v・ctx.Err() = %v, want 呼ばれた・取り消し済み",
			stopped.Load(), ctx.Err())
	}
}

// 以下は、実物の組み立て（実DB）のテストで使う値と準備です。鍵はテスト用のダミーです。
const (
	testJWTSecretKey  = "server-test-jwt-secret-key"
	testSecretKeyBase = "server-test-secret-key-base"
	testPassword      = "secret123"
)

// ロールの値です（user_roles.name の整数）。
const (
	studentRole = 1
	teacherRole = 2
)

var testPasswordHash = sync.OnceValues(func() (string, error) {
	return password.Hash(testPassword)
})

// testServer は、テスト用のトランザクション上に組み立てたルーターと、そこに用意した高校・学年です。
type testServer struct {
	router   *gin.Engine
	tx       *gorm.DB
	app      *app
	schoolID uint
	gradeID  uint
}

// newTestTx は、認証が使うテーブルを用意し、テストの終了時に巻き戻すトランザクションを返します。
func newTestTx(t *testing.T) *gorm.DB {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Users, testdb.UserPersonalInfos, testdb.TeacherPermissions)

	return testdb.Begin(t, db)
}

func testConfig(appEnv string) *config.Config {
	return &config.Config{
		AppEnv: appEnv, FrontendURL: "http://front", RedisURL: os.Getenv("TEST_REDIS_URL"),
		JWTSecretKey: testJWTSecretKey, SecretKeyBase: testSecretKeyBase,
	}
}

// newTestServer は、appEnv の設定でルーターを組み立て、高校と学年を1件ずつ用意します。
func newTestServer(t *testing.T, appEnv string) *testServer {
	t.Helper()

	gin.SetMode(gin.TestMode)

	tx := newTestTx(t)
	s := &testServer{tx: tx}
	assembleTestServer(t, s, testConfig(appEnv))

	suffix := testdb.Unique(t)
	prefecture := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + suffix})
	s.schoolID = testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"name": "高校" + suffix, "prefecture_id": prefecture, "school_code": "S" + suffix,
	})
	s.gradeID = testdb.Insert(t, tx, testdb.Grades, map[string]any{
		"high_school_id": s.schoolID, "year": 1,
	})

	return s
}

// assembleTestServer は、本番と同じ組み立てでルーターを作ります。
// モデルとポリシーのファイルは go/ の直下から読むため、作業ディレクトリを移します。
func assembleTestServer(t *testing.T, s *testServer, cfg *config.Config) {
	t.Helper()

	t.Chdir("../..")

	logger := slog.New(slog.DiscardHandler)

	a, err := setup(cfg, logger, s.tx)
	if err != nil {
		t.Fatalf("setup() error = %v", err)
	}

	s.app = a
	s.router = newRouter(logger, a)
}

// roleID は、user_roles.name が一意なため、既にあるロールはそのIDを返します。
func (s *testServer) roleID(t *testing.T, name int) uint {
	t.Helper()

	var ids []uint
	if err := s.tx.Raw("SELECT id FROM user_roles WHERE name = ?", name).Scan(&ids).Error; err != nil {
		t.Fatalf("ロールの検索に失敗しました: %v", err)
	}

	if len(ids) > 0 {
		return ids[0]
	}

	return testdb.Insert(t, s.tx, testdb.UserRoles, map[string]any{"name": name})
}

// account は、用意した高校・学年に所属し、testPassword でログインできる利用者を作ります。
func (s *testServer) account(t *testing.T, role int) (id uint, email string) {
	t.Helper()

	hash, err := testPasswordHash()
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	suffix := testdb.Unique(t)
	email = "server" + suffix + "@example.com"
	id = testdb.Insert(t, s.tx, testdb.Users, map[string]any{
		"email": email, "encrypted_password": hash, "jti": "jti-" + suffix,
		"name": "山田太郎", "name_kana": "ヤマダタロウ", "user_role_id": s.roleID(t, role),
		"high_school_id": s.schoolID, "grade_id": s.gradeID,
	})

	return id, email
}

// grantPermission は、教員に権限設定を付けます。gradeScope は 0 が own_grade、1 が all_grades です。
func (s *testServer) grantPermission(t *testing.T, teacherID uint, gradeScope int, manage bool) {
	t.Helper()

	testdb.Insert(t, s.tx, testdb.TeacherPermissions, map[string]any{
		"user_id": teacherID, "grade_scope": gradeScope, "manage_other_teachers": manage,
	})
}

// request は、token があれば Bearer トークンを付けてリクエストを送ります。
func (s *testServer) request(method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	return w
}

func (s *testServer) requestLogin(email string) *httptest.ResponseRecorder {
	body := `{"email":"` + email + `","password":"` + testPassword + `"}`

	return s.request(http.MethodPost, "/api/v1/user/login", body, "")
}

// login は、ログインして、Cookie に設定されたアクセストークンを返します。
func (s *testServer) login(t *testing.T, email string) string {
	t.Helper()

	w := s.requestLogin(email)
	requireCode(t, w, http.StatusOK)

	return accessTokenCookie(t, w).Value
}

func accessTokenCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()

	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "access_token" {
			return cookie
		}
	}

	t.Fatalf("access_token の Cookie がありません（%d %s）", w.Code, w.Body.String())

	return nil
}

func requireCode(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()

	if w.Code != want {
		t.Fatalf("status = %d, want %d（%s）", w.Code, want, w.Body.String())
	}
}

// userField は、本文の {"user": {...}} から項目を取り出します。
func userField(t *testing.T, w *httptest.ResponseRecorder, name string) any {
	t.Helper()

	var body struct {
		User map[string]any `json:"user"`
	}

	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("本文の解析に失敗しました: %v（%s）", err, w.Body.String())
	}

	return body.User[name]
}

// assertRoutes は、router に登録されたルートが want と一致することを確かめます。
func assertRoutes(t *testing.T, router *gin.Engine, want []string) {
	t.Helper()

	var got []string
	for _, r := range router.Routes() {
		got = append(got, r.Method+" "+r.Path)
	}

	slices.Sort(got)
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Errorf("routes = %v, want %v", got, want)
	}
}

func TestServer_StartupRequiresKeys(t *testing.T) {
	logger := slog.New(slog.DiscardHandler)

	for _, tt := range []struct {
		name, jwtKey, keyBase string
		wantNames             []string
	}{
		{name: "JWTの鍵が無い", keyBase: testSecretKeyBase,
			wantNames: []string{"DEVISE_JWT_SECRET_KEY"}},
		{name: "ダイジェストの鍵が無い", jwtKey: testJWTSecretKey,
			wantNames: []string{"SECRET_KEY_BASE"}},
		{name: "どちらも空白だけ", jwtKey: " ", keyBase: " ",
			wantNames: []string{"DEVISE_JWT_SECRET_KEY", "SECRET_KEY_BASE"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir("../..")

			cfg := &config.Config{JWTSecretKey: tt.jwtKey, SecretKeyBase: tt.keyBase}

			a, err := setup(cfg, logger, nil)
			if err == nil || a != nil {
				t.Fatalf("setup() = %v, %v, want エラー", a, err)
			}

			for _, name := range tt.wantNames {
				if !strings.Contains(err.Error(), name) {
					t.Errorf("error = %v, want %s を含む", err, name)
				}
			}
		})
	}

	t.Run("Redisの接続先が解釈できない", func(t *testing.T) {
		t.Chdir("../..")

		cfg := testConfig("")
		cfg.RedisURL = ""
		if a, err := setup(cfg, logger, nil); err == nil || a != nil {
			t.Fatalf("setup() = %v, %v, want エラー", a, err)
		}
	})

	t.Run("認可の設定が読めない", func(t *testing.T) {
		// cmd/server には model.conf が無い
		if a, err := setup(testConfig(""), logger, nil); err == nil || a != nil {
			t.Fatalf("setup() = %v, %v, want エラー", a, err)
		}
	})
}

func TestServer_Routes(t *testing.T) {
	router := newOfflineRouter(t, slog.New(slog.DiscardHandler))

	assertRoutes(t, router, []string{
		"POST /api/v1/user/login",
		"DELETE /api/v1/user/logout",
		"GET /api/v1/me",
		"POST /api/v1/student/signup",
		"POST /api/v1/teacher/signup",
		"POST /api/v1/admin/signup",
		"POST /api/v1/password/reset/request",
		"PATCH /api/v1/password/reset",
		"POST /api/v1/password/verify",
		"PATCH /api/v1/profile",
		"GET /api/v1/teacher/permissions",
		"GET /api/v1/teacher/permissions/:id",
		"PATCH /api/v1/teacher/permissions/:id",
		"GET /api/v1/prefectures",
		"GET /api/v1/high_schools",
		"GET /api/v1/high_schools/:id/grades",
		"GET /api/v1/addresses",
		"GET /api/v1/student/courses",
		"GET /api/v1/student/goals",
		"GET /api/v1/student/goals/:id",
		"POST /api/v1/student/goals",
		"PATCH /api/v1/student/goals/:id",
		"DELETE /api/v1/student/goals/:id",
		"GET /api/v1/student/tasks",
		"GET /api/v1/student/tasks/:id",
		"POST /api/v1/student/tasks",
		"PATCH /api/v1/student/tasks/:id",
		"GET /api/v1/student/tasks/:id/units/:unit_id",
		"GET /api/v1/student/draft_tasks/:id",
		"POST /api/v1/student/draft_tasks",
		"GET /api/v1/student/tasks/:id/units/:unit_id/questions",
		"GET /api/v1/student/tasks/:id/units/:unit_id/confirmation",
		"POST /api/v1/student/tasks/:id/units/:unit_id/answers",
		"PATCH /api/v1/student/tasks/:id/units/:unit_id/answers",
		"PATCH /api/v1/student/tasks/:id/submission",
		"POST /api/v1/student/tasks/:id/units/:unit_id/study_logs",
		"PATCH /api/v1/student/tasks/:id/units/:unit_id/study_logs/:study_log_id",
		"GET /api/v1/student/dashboard",
	})
}

// dbがnilのため、DBを使うハンドラはpanicします。
func TestServer_RecoversFromPanic(t *testing.T) {
	var buf bytes.Buffer

	router := newOfflineRouter(t, slog.New(slog.NewTextHandler(&buf, nil)))

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/prefectures", nil))

	const wantBody = `{"errors":["internal server error"]}`
	if w.Code != http.StatusInternalServerError || w.Body.String() != wantBody {
		t.Errorf("status = %d, body = %q, want 500, %s", w.Code, w.Body.String(), wantBody)
	}

	if log := buf.String(); !strings.Contains(log, "status=500") {
		t.Errorf("アクセスログに500がありません: %q", log)
	}
}

func TestServer_Logout(t *testing.T) {
	s := newTestServer(t, "")
	_, email := s.account(t, teacherRole)
	token := s.login(t, email)

	requireCode(t, s.request(http.MethodGet, "/api/v1/me", "", token), http.StatusOK)
	requireCode(t, s.request(http.MethodDelete, "/api/v1/user/logout", "", token), http.StatusOK)
	requireCode(t, s.request(http.MethodGet, "/api/v1/me", "", token), http.StatusUnauthorized)
}

func TestServer_SecureCookie(t *testing.T) {
	for _, tt := range []struct {
		appEnv string
		want   bool
	}{
		{appEnv: "production", want: true},
		{appEnv: "development"},
		{appEnv: ""},
	} {
		t.Run("APP_ENV="+tt.appEnv, func(t *testing.T) {
			s := newTestServer(t, tt.appEnv)
			_, email := s.account(t, teacherRole)

			w := s.requestLogin(email)
			requireCode(t, w, http.StatusOK)

			if got := accessTokenCookie(t, w).Secure; got != tt.want {
				t.Errorf("Secure = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestServer_Wiring(t *testing.T) {
	t.Run("teacher_permissionを含む教員ログイン", assertTeacherLogin)
	t.Run("PATCH profile", assertPatchProfile)
	t.Run("招待トークンの発行", assertPasswordSetupToken)
	t.Run("ユーザー情報一式の取得", assertGetCurrentUser)
}

func assertTeacherLogin(t *testing.T) {
	s := newTestServer(t, "")
	id, email := s.account(t, teacherRole)
	s.grantPermission(t, id, 0, true)

	w := s.requestLogin(email)
	requireCode(t, w, http.StatusOK)

	permission, ok := userField(t, w, "teacher_permission").(map[string]any)
	if !ok || permission["grade_scope"] != "own_grade" || permission["manage_other_teachers"] != true {
		t.Errorf("teacher_permission = %v, want own_grade・true", permission)
	}
}

// assertPatchProfile は、profile が authentication から更新後のユーザー情報一式を受け取れることを
// 確かめます。
func assertPatchProfile(t *testing.T) {
	s := newTestServer(t, "")
	_, email := s.account(t, teacherRole)
	token := s.login(t, email)

	w := s.request(http.MethodPatch, "/api/v1/profile",
		`{"name":"新","name_kana":"シン","gender":"other"}`, token)
	requireCode(t, w, http.StatusOK)

	if got := userField(t, w, "name"); got != "新" {
		t.Errorf("name = %v, want 新", got)
	}

	if got := userField(t, w, "email"); got != email {
		t.Errorf("email = %v, want %s", got, email)
	}
}

// assertPasswordSetupToken は、user の招待メール（その場の送信とジョブ）が authentication の
// トークン発行に届くことと、発行したトークンが使えることを確かめます。
func assertPasswordSetupToken(t *testing.T) {
	s := newTestServer(t, "")
	id, _ := s.account(t, teacherRole)

	result, err := s.app.userCtx.RequestInvitationEmail(t.Context(), id, user.DeliveryImmediate)
	if err != nil || result != user.InvitationSent {
		t.Fatalf("RequestInvitationEmail() = %v, %v, want 送信済み", result, err)
	}

	job := newJobHandlers(s.app.userCtx)[user.InvitationEmailJobType]
	payload := []byte(`{"user_id":` + strconv.FormatUint(uint64(id), 10) + `}`)
	if err = job(t.Context(), payload); err != nil {
		t.Fatalf("招待メールのジョブ error = %v", err)
	}

	token, err := s.app.authCtx.IssuePasswordSetupToken(t.Context(), id)
	if err != nil || token == "" {
		t.Fatalf("IssuePasswordSetupToken() = %q, %v, want トークン", token, err)
	}

	body := `{"reset_password_token":"` + token + `"}`
	requireCode(t, s.request(http.MethodPost, "/api/v1/password/verify", body, ""), http.StatusOK)
}

func assertGetCurrentUser(t *testing.T) {
	s := newTestServer(t, "")
	id, email := s.account(t, teacherRole)
	s.grantPermission(t, id, 1, true)

	got, err := s.app.authCtx.GetCurrentUser(t.Context(), id)
	if err != nil {
		t.Fatalf("GetCurrentUser() error = %v", err)
	}

	school, grade, permission := got.HighSchool, got.Grade, got.TeacherPermission
	summary := got.Profile

	if got.AccountID != id || got.Email != email || summary.Name != "山田太郎" || summary.Address != nil {
		t.Errorf("GetCurrentUser() = %+v, want アカウント%dの情報", got, id)
	}

	if school == nil || school.ID != s.schoolID || grade == nil || grade.ID != s.gradeID {
		t.Errorf("所属 = %+v, %+v, want 高校%d・学年%d", school, grade, s.schoolID, s.gradeID)
	}

	if permission == nil || permission.GradeScope != "all_grades" || !permission.ManageOtherTeachers {
		t.Errorf("TeacherPermission = %+v, want all_grades・true", permission)
	}
}

func TestServer_AuthRequirement(t *testing.T) {
	t.Run("認証なしで到達し正常な入力で2xx", assertPublicEndpoints)
	t.Run("認証なしは401", assertRejectsAnonymous)
	t.Run("有効なトークンは2xx", assertAllowsAuthenticated)
	t.Run("権限が無い場合は403", assertForbidsWithoutPermission)
}

// expectation は、1件のリクエストと、期待するステータスです。
type expectation struct {
	method, path, body string
	want               int
}

func (s *testServer) expect(t *testing.T, token string, cases []expectation) {
	t.Helper()

	for _, c := range cases {
		w := s.request(c.method, c.path, c.body, token)
		if w.Code != c.want {
			t.Errorf("%s %s: status = %d, want %d（%s）",
				c.method, c.path, w.Code, c.want, w.Body.String())
		}
	}
}

func (s *testServer) signUpBody(role, email string) string {
	return fmt.Sprintf(`{"user":{"email":%q,"password":%q,"password_confirmation":%q,`+
		`"name":"山田花子","name_kana":"ヤマダハナコ","user_role_name":%q,`+
		`"high_school_id":%d,"grade_id":%d}}`,
		email, testPassword, testPassword, role, s.schoolID, s.gradeID)
}

func assertPublicEndpoints(t *testing.T) {
	s := newTestServer(t, "")
	id, email := s.account(t, teacherRole)

	for _, role := range []user.Role{user.RoleStudent, user.RoleAdmin} {
		name, err := user.RoleName(role)
		if err != nil {
			t.Fatalf("RoleName() error = %v", err)
		}

		s.roleID(t, int(name))
	}

	signUp := func(role string) expectation {
		address := role + testdb.Unique(t) + "@example.com"

		return expectation{
			http.MethodPost, "/api/v1/" + role + "/signup", s.signUpBody(role, address),
			http.StatusCreated,
		}
	}
	grades := fmt.Sprintf("/api/v1/high_schools/%d/grades", s.schoolID)

	s.expect(t, "", []expectation{
		{http.MethodPost, "/api/v1/user/login",
			`{"email":"` + email + `","password":"` + testPassword + `"}`, http.StatusOK},
		signUp("student"), signUp("teacher"), signUp("admin"),
		{http.MethodPost, "/api/v1/password/reset/request",
			`{"email":"` + email + `"}`, http.StatusOK},
		{http.MethodGet, "/api/v1/prefectures", "", http.StatusOK},
		{http.MethodGet, "/api/v1/high_schools", "", http.StatusOK},
		{http.MethodGet, grades, "", http.StatusOK},
	})

	// 依頼の応答にトークンは含まれないため、続く2本に使うトークンは公開操作で発行する
	token, err := s.app.authCtx.IssuePasswordSetupToken(t.Context(), id)
	if err != nil {
		t.Fatalf("IssuePasswordSetupToken() error = %v", err)
	}

	s.expect(t, "", []expectation{
		{http.MethodPost, "/api/v1/password/verify",
			`{"reset_password_token":"` + token + `"}`, http.StatusOK},
		{http.MethodPatch, "/api/v1/password/reset",
			`{"password_reset":{"reset_password_token":"` + token +
				`","password":"newsecret123","password_confirmation":"newsecret123"}}`, http.StatusOK},
	})
}

// protectedEndpoints は、認証が必要なエンドポイントです。ログアウトは、後の確認に影響するため最後に置きます。
func (s *testServer) protectedEndpoints(t *testing.T, targetID uint) []expectation {
	t.Helper()

	var prefectureID uint
	err := s.tx.Raw("SELECT prefecture_id FROM high_schools WHERE id = ?", s.schoolID).
		Scan(&prefectureID).Error
	if err != nil {
		t.Fatalf("都道府県の取得に失敗しました: %v", err)
	}

	target := fmt.Sprintf("/api/v1/teacher/permissions/%d", targetID)

	return []expectation{
		{http.MethodGet, "/api/v1/me", "", http.StatusOK},
		{http.MethodPatch, "/api/v1/profile", `{"name":"新","name_kana":"シン","gender":"other"}`,
			http.StatusOK},
		{http.MethodGet, "/api/v1/teacher/permissions", "", http.StatusOK},
		{http.MethodGet, target, "", http.StatusOK},
		{http.MethodPatch, target, `{"teacher_permission":{"grade_scope":"all_grades",` +
			`"manage_other_teachers":false,"lock_version":0}}`, http.StatusOK},
		{http.MethodGet, fmt.Sprintf("/api/v1/addresses?prefecture_id=%d", prefectureID), "",
			http.StatusOK},
		{http.MethodDelete, "/api/v1/user/logout", "", http.StatusOK},
	}
}

func assertRejectsAnonymous(t *testing.T) {
	s := newTestServer(t, "")

	cases := append(s.protectedEndpoints(t, 1), goalEndpoints()...)
	cases = append(cases, taskEndpoints()...)
	for i := range cases {
		cases[i].want = http.StatusUnauthorized
	}

	s.expect(t, "", cases)
}

func assertAllowsAuthenticated(t *testing.T) {
	s := newTestServer(t, "")
	operatorID, email := s.account(t, teacherRole)
	s.grantPermission(t, operatorID, 1, true)
	targetID, _ := s.account(t, teacherRole)
	s.grantPermission(t, targetID, 0, false)

	s.expect(t, s.login(t, email), s.protectedEndpoints(t, targetID))
}

// assertForbidsWithoutPermission は、生徒が教員のパスで403になり、ロールを問わないパスは
// 2xxになることと、他教員の管理権限の無い教員が更新で403になることを確かめます。
func assertForbidsWithoutPermission(t *testing.T) {
	s := newTestServer(t, "")
	_, studentEmail := s.account(t, studentRole)
	teacherID, teacherEmail := s.account(t, teacherRole)
	s.grantPermission(t, teacherID, 1, false)
	targetID, _ := s.account(t, teacherRole)
	s.grantPermission(t, targetID, 0, false)

	target := fmt.Sprintf("/api/v1/teacher/permissions/%d", targetID)
	body := `{"teacher_permission":{"grade_scope":"all_grades",` +
		`"manage_other_teachers":false,"lock_version":0}}`

	s.expect(t, s.login(t, studentEmail), []expectation{
		{http.MethodGet, "/api/v1/teacher/permissions", "", http.StatusForbidden},
		{http.MethodGet, target, "", http.StatusForbidden},
		{http.MethodPatch, target, body, http.StatusForbidden},
		{http.MethodGet, "/api/v1/me", "", http.StatusOK},
		{http.MethodDelete, "/api/v1/user/logout", "", http.StatusOK},
	})
	teacherCases := []expectation{{http.MethodPatch, target, body, http.StatusForbidden}}
	for _, c := range goalEndpoints() {
		c.want = http.StatusForbidden
		teacherCases = append(teacherCases, c)
	}
	s.expect(t, s.login(t, teacherEmail), teacherCases)

	tasks := taskEndpoints()
	for i := range tasks {
		tasks[i].want = http.StatusForbidden
	}
	s.expect(t, s.login(t, teacherEmail), tasks)
}

const studentCoursesPath = "/api/v1/student/courses"

// courseServer は、コース一覧を確かめるためのサーバーと、生徒のトークンです。
type courseServer struct {
	*testServer
	token                              string
	mathName                           string
	math, english, deletedCourse, unit uint
}

// newCourseServer は、数学の2コース（1件は削除済み）と英語の1コース、単元1件を用意します。
func newCourseServer(t *testing.T) courseServer {
	t.Helper()

	testdb.CreateTables(t, testdb.Open(t), testdb.Subjects, testdb.Courses, testdb.Units)

	s := courseServer{testServer: newTestServer(t, "")}
	_, email := s.account(t, studentRole)
	s.token = s.login(t, email)

	s.mathName = "数学" + testdb.Unique(t)
	math := testdb.Insert(t, s.tx, testdb.Subjects, map[string]any{"name": s.mathName})
	english := testdb.Insert(t, s.tx, testdb.Subjects,
		map[string]any{"name": "英語" + testdb.Unique(t)})
	course := func(subject uint, extra map[string]any) uint {
		values := map[string]any{"subject_id": subject, "level_name": "標準"}
		maps.Copy(values, extra)

		return testdb.Insert(t, s.tx, testdb.Courses, values)
	}
	s.math = course(math, nil)
	s.english = course(english, nil)
	s.deletedCourse = course(math, map[string]any{"deleted_at": time.Now().UTC()})
	s.unit = testdb.Insert(t, s.tx, testdb.Units,
		map[string]any{"course_id": s.math, "unit_name": "方程式"})

	return s
}

// courseUnits は、コース一覧を取得して、コースの識別子ごとの単元の識別子を返します。
func (s courseServer) courseUnits(t *testing.T, query string) map[uint][]uint {
	t.Helper()

	w := s.request(http.MethodGet, studentCoursesPath+query, "", s.token)
	requireCode(t, w, http.StatusOK)

	var body []struct {
		ID    uint `json:"id"`
		Units []struct {
			ID uint `json:"id"`
		} `json:"units"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("本文の解析に失敗しました: %v（%s）", err, w.Body.String())
	}

	got := map[uint][]uint{}
	for _, c := range body {
		got[c.ID] = []uint{}
		for _, u := range c.Units {
			got[c.ID] = append(got[c.ID], u.ID)
		}
	}

	return got
}

func TestCurriculumCourses(t *testing.T) {
	t.Run("組み立てて200が返る", assertCoursesAssembled)
	t.Run("コース一覧のエンドポイントが登録されていること", assertCoursesRoute)
	t.Run("エンドポイント経由でコースと単元が取得できること", assertCoursesWithUnits)
	t.Run("科目名で絞り込めること", assertCoursesBySubject)
	t.Run("論理削除済みのコースが含まれること", assertDeletedCourses)
	t.Run("生徒は200で教員は403", assertCoursesByRole)
	t.Run("未認証・studentロール以外のユーザーがアクセスした場合に拒否されること",
		assertCoursesRejected)
}

func assertCoursesAssembled(t *testing.T) {
	s := newCourseServer(t)

	requireCode(t, s.request(http.MethodGet, studentCoursesPath, "", s.token), http.StatusOK)
}

func assertCoursesRoute(t *testing.T) {
	router := newOfflineRouter(t, slog.New(slog.DiscardHandler))

	registered := slices.ContainsFunc(router.Routes(), func(r gin.RouteInfo) bool {
		return r.Method == http.MethodGet && r.Path == studentCoursesPath
	})
	if !registered {
		t.Errorf("GET %s が登録されていません", studentCoursesPath)
	}
}

func assertCoursesWithUnits(t *testing.T) {
	s := newCourseServer(t)

	got := s.courseUnits(t, "")
	if len(got) != 3 || !slices.Equal(got[s.math], []uint{s.unit}) || len(got[s.english]) != 0 {
		t.Errorf("courses = %v", got)
	}
}

func assertCoursesBySubject(t *testing.T) {
	s := newCourseServer(t)

	got := s.courseUnits(t, "?subject="+url.QueryEscape(s.mathName))
	if _, ok := got[s.english]; ok || len(got) != 2 {
		t.Errorf("courses = %v, want 数学の2件", got)
	}
}

func assertDeletedCourses(t *testing.T) {
	s := newCourseServer(t)

	if got := s.courseUnits(t, ""); got[s.deletedCourse] == nil {
		t.Errorf("courses = %v, want 削除済みの%dを含む", got, s.deletedCourse)
	}
}

func assertCoursesByRole(t *testing.T) {
	s := newCourseServer(t)
	_, teacherEmail := s.account(t, teacherRole)

	s.expect(t, s.token, []expectation{
		{http.MethodGet, studentCoursesPath, "", http.StatusOK},
	})
	s.expect(t, s.login(t, teacherEmail), []expectation{
		{http.MethodGet, studentCoursesPath, "", http.StatusForbidden},
	})
}

func assertCoursesRejected(t *testing.T) {
	s := newCourseServer(t)
	s.expect(t, "", []expectation{
		{http.MethodGet, studentCoursesPath, "", http.StatusUnauthorized},
	})

	name, err := user.RoleName(user.RoleAdmin)
	if err != nil {
		t.Fatalf("RoleName() error = %v", err)
	}
	for _, role := range []int{teacherRole, int(name)} {
		_, email := s.account(t, role)

		w := s.request(http.MethodGet, studentCoursesPath, "", s.login(t, email))
		const want = `{"errors":["この操作を行う権限がありません"]}`
		if w.Code != http.StatusForbidden || w.Body.String() != want {
			t.Errorf("role=%d: status = %d, body = %s", role, w.Code, w.Body.String())
		}
	}
}

const studentGoalsPath = "/api/v1/student/goals"

const goalBodyJSON = `{"goal":{"title":"目標","description":"説明","due_date":"2026-12-27"}}`

// goalEndpoints は、生徒向けの目標のエンドポイントです。
func goalEndpoints() []expectation {
	return []expectation{
		{method: http.MethodGet, path: studentGoalsPath},
		{method: http.MethodGet, path: studentGoalsPath + "/1"},
		{method: http.MethodPost, path: studentGoalsPath, body: goalBodyJSON},
		{method: http.MethodPatch, path: studentGoalsPath + "/1", body: goalBodyJSON},
		{method: http.MethodDelete, path: studentGoalsPath + "/1"},
	}
}

// goalServer は、目標の操作を確かめるためのサーバーと、生徒のトークンです。
type goalServer struct {
	*testServer
	userID uint
	token  string
}

func newGoalServer(t *testing.T) goalServer {
	t.Helper()

	testdb.CreateTables(t, testdb.Open(t), testdb.TaskUnits)

	s := goalServer{testServer: newTestServer(t, "")}
	id, email := s.account(t, studentRole)
	s.userID = id
	s.token = s.login(t, email)

	return s
}

// createGoal は、目標を作成して、目標のパスと識別子を返します。
func (s goalServer) createGoal(t *testing.T) (path string, id uint) {
	t.Helper()

	w := s.request(http.MethodPost, studentGoalsPath, goalBodyJSON, s.token)
	requireCode(t, w, http.StatusCreated)
	if err := json.Unmarshal(w.Body.Bytes(), &id); err != nil {
		t.Fatalf("識別子の解析に失敗しました: %v（%s）", err, w.Body.String())
	}

	return fmt.Sprintf("%s/%d", studentGoalsPath, id), id
}

// addTask は、目標に status のタスクを1件と、その単元を用意します。
func (s goalServer) addTask(t *testing.T, goalID uint, status int) {
	t.Helper()

	task := testdb.Insert(t, s.tx, testdb.Tasks, map[string]any{
		"user_id": s.userID, "goal_id": goalID, "title": "タスク", "content": "内容",
		"status": status,
	})
	subject := testdb.Insert(t, s.tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, s.tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	unit := testdb.Insert(t, s.tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "方程式"})
	testdb.Insert(t, s.tx, testdb.TaskUnits, map[string]any{"task_id": task, "unit_id": unit})
}

// requireNoUnits は、GET の応答が200で、タスクを含み、units を含まないことを確かめます。
func (s goalServer) requireNoUnits(t *testing.T, path string) {
	t.Helper()

	w := s.request(http.MethodGet, path, "", s.token)
	requireCode(t, w, http.StatusOK)
	body := w.Body.String()
	if !strings.Contains(body, `"title":"タスク"`) || strings.Contains(body, `"units"`) {
		t.Errorf("GET %s: body = %s, want units を含まないタスク", path, body)
	}
}

// requireBody は、GET の応答が200で、本文が parts をすべて含むことを確かめます。
func (s goalServer) requireBody(t *testing.T, path string, parts ...string) {
	t.Helper()

	w := s.request(http.MethodGet, path, "", s.token)
	requireCode(t, w, http.StatusOK)
	for _, part := range parts {
		if !strings.Contains(w.Body.String(), part) {
			t.Errorf("GET %s: body = %s, want %s を含む", path, w.Body.String(), part)
		}
	}
}

func TestServer_Goals(t *testing.T) {
	t.Run("他の生徒は404", assertOthersGoalNotFound)
	t.Run("作成から削除まで", assertGoalLifecycle)
	t.Run("再評価が反映される", assertGoalReevaluated)
}

func assertOthersGoalNotFound(t *testing.T) {
	s := newGoalServer(t)
	path, _ := s.createGoal(t)
	_, email := s.account(t, studentRole)

	s.expect(t, s.login(t, email), []expectation{
		{http.MethodGet, path, "", http.StatusNotFound},
		{http.MethodPatch, path, goalBodyJSON, http.StatusNotFound},
		{http.MethodDelete, path, "", http.StatusNotFound},
	})
	s.requireBody(t, path, `"title":"目標"`)
}

func assertGoalLifecycle(t *testing.T) {
	s := newGoalServer(t)
	path, id := s.createGoal(t)
	s.requireBody(t, studentGoalsPath, `"title":"目標"`, `"total_count":1`)
	s.requireBody(t, path, `"due_date":"2026/12/27"`, `"tasks":[]`)

	s.expect(t, s.token, []expectation{
		{http.MethodPatch, path, `{"goal":{"title":"変更後","due_date":"2027-01-02"}}`,
			http.StatusOK},
	})
	s.requireBody(t, path, `"title":"変更後"`, `"description":null`, `"due_date":"2027/01/02"`)

	s.addTask(t, id, 0)
	s.requireNoUnits(t, path)
	s.requireNoUnits(t, studentGoalsPath)

	s.expect(t, s.token, []expectation{
		{http.MethodDelete, path, "", http.StatusNoContent},
		{http.MethodGet, path, "", http.StatusNotFound},
		{http.MethodDelete, path, "", http.StatusNotFound},
	})
	s.requireBody(t, studentGoalsPath, `"goals":[]`, `"total_pages":0`)
}

func assertGoalReevaluated(t *testing.T) {
	s := newGoalServer(t)
	path, id := s.createGoal(t)
	s.addTask(t, id, 2)

	if _, err := s.app.goalManagementCtx.ReevaluateGoalStatus(t.Context(), id); err != nil {
		t.Fatalf("ReevaluateGoalStatus() error = %v", err)
	}

	s.requireBody(t, path, `"status":"completed","due_date"`)
	s.requireBody(t, studentGoalsPath, `"status":"completed","due_date"`)
	s.expect(t, s.token, []expectation{
		{http.MethodDelete, path, "", http.StatusUnprocessableEntity},
	})
}

const studentTasksPath = "/api/v1/student/tasks"

// taskBodyJSON は、goalID の目標に unitID の単元を紐づけるタスクの本文です。
func taskBodyJSON(goalID, unitID uint) string {
	return fmt.Sprintf(`{"task":{"goal_id":%d,"title":"タスク","content":"内容",`+
		`"priority":"high","due_date":"2026-12-20","unit_ids":[%d]}}`, goalID, unitID)
}

// taskEndpoints は、生徒向けのタスクのエンドポイントです。
func taskEndpoints() []expectation {
	return []expectation{
		{method: http.MethodGet, path: studentTasksPath},
		{method: http.MethodGet, path: studentTasksPath + "/1"},
		{method: http.MethodPost, path: studentTasksPath, body: taskBodyJSON(1, 1)},
		{method: http.MethodPatch, path: studentTasksPath + "/1", body: taskBodyJSON(1, 1)},
	}
}

// taskServer は、目標に紐づくタスクを1件作成した状態のサーバーです。
type taskServer struct {
	goalServer
	goalPath, taskPath   string
	goalID, taskID, unit uint
}

func newTaskServer(t *testing.T) taskServer {
	t.Helper()

	testdb.CreateTables(t, testdb.Open(t), testdb.QuestionHistories)

	s := taskServer{goalServer: newGoalServer(t)}
	s.goalPath, s.goalID = s.createGoal(t)
	subject := testdb.Insert(t, s.tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, s.tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	s.unit = testdb.Insert(t, s.tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "方程式"})

	s.expect(t, s.token, []expectation{
		{http.MethodPost, studentTasksPath, taskBodyJSON(s.goalID, s.unit), http.StatusCreated},
	})
	s.taskID = s.listedTaskID(t)
	s.taskPath = fmt.Sprintf("%s/%d", studentTasksPath, s.taskID)

	return s
}

// listedTaskID は、一覧に1件だけあるタスクの識別子を返します。
func (s taskServer) listedTaskID(t *testing.T) uint {
	t.Helper()

	w := s.request(http.MethodGet, studentTasksPath, "", s.token)
	requireCode(t, w, http.StatusOK)

	var body struct {
		Tasks []struct {
			ID uint `json:"id"`
		} `json:"tasks"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || len(body.Tasks) != 1 {
		t.Fatalf("一覧の解析に失敗しました: %v（%s）", err, w.Body.String())
	}

	return body.Tasks[0].ID
}

func TestServer_TaskFlow(t *testing.T) {
	t.Run("作成から更新まで", assertTaskLifecycle)
	t.Run("他の生徒は404", assertOthersTaskNotFound)
	t.Run("着手の反映", assertTaskStartReflected)
	t.Run("目標の再評価", assertTaskStartReevaluatesGoal)
}

func assertTaskLifecycle(t *testing.T) {
	s := newTaskServer(t)
	s.requireBody(t, studentTasksPath, `"unit_name":"方程式"`, `"total_count":1`)
	s.requireBody(t, s.taskPath, `"title":"タスク"`, `"due_date":"2026/12/20"`,
		`"subject_name":"教科`, `"started":false`)
	s.requireNoUnits(t, s.goalPath)

	s.expect(t, s.token, []expectation{
		{http.MethodPatch, s.taskPath, `{"task":{"title":"変更後","content":"内容",` +
			`"priority":"low","due_date":"2026-12-21","unit_ids":[]}}`, http.StatusOK},
	})
	s.requireBody(t, s.taskPath, `"title":"変更後"`, `"priority":"low"`,
		`"due_date":"2026/12/21"`, `"units":[]`)
}

func assertOthersTaskNotFound(t *testing.T) {
	s := newTaskServer(t)
	_, email := s.account(t, studentRole)

	s.expect(t, s.login(t, email), []expectation{
		{http.MethodGet, s.taskPath, "", http.StatusNotFound},
		{http.MethodPatch, s.taskPath, taskBodyJSON(s.goalID, s.unit), http.StatusNotFound},
	})
	s.requireBody(t, s.taskPath, `"title":"タスク"`)
}

func assertTaskStartReflected(t *testing.T) {
	s := newTaskServer(t)
	s.requireBody(t, s.taskPath, `"status":"not_started"`)

	if _, err := s.app.taskManagementCtx.StartTask(t.Context(), s.taskID); err != nil {
		t.Fatalf("StartTask() error = %v", err)
	}

	s.requireBody(t, studentTasksPath, `"status":"in_progress"`)
	s.requireBody(t, s.taskPath, `"status":"in_progress"`)
}

func assertTaskStartReevaluatesGoal(t *testing.T) {
	s := newTaskServer(t)
	s.requireBody(t, s.goalPath, `"status":"not_started","due_date"`)

	if _, err := s.app.taskManagementCtx.StartTask(t.Context(), s.taskID); err != nil {
		t.Fatalf("StartTask() error = %v", err)
	}

	s.requireBody(t, s.goalPath, `"status":"in_progress","due_date"`)
}

const studentDraftTasksPath = "/api/v1/student/draft_tasks"

func TestNewRouter_DraftTaskRoutes(t *testing.T) {
	router := newOfflineRouter(t, slog.New(slog.DiscardHandler))

	// 一覧取得・更新・削除の経路は無い
	var got []string
	for _, r := range router.Routes() {
		if strings.HasPrefix(r.Path, studentDraftTasksPath) {
			got = append(got, r.Method+" "+r.Path)
		}
	}
	slices.Sort(got)
	want := []string{
		"GET " + studentDraftTasksPath + "/:id",
		"POST " + studentDraftTasksPath,
	}
	if !slices.Equal(got, want) {
		t.Errorf("routes = %v, want %v", got, want)
	}

	for _, c := range draftTaskEndpoints(studentDraftTasksPath+"/1", "{}") {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: status = %d, want 401", c.method, c.path, w.Code)
		}
	}
}

// draftTaskEndpoints は、生徒向けの下書きタスクのエンドポイントです。
func draftTaskEndpoints(path, body string) []expectation {
	return []expectation{
		{method: http.MethodGet, path: path},
		{method: http.MethodPost, path: studentDraftTasksPath, body: body},
	}
}

// draftTaskBodyJSON は、goalID の目標に unitID の単元を紐づける下書きタスクの本文です。
func draftTaskBodyJSON(goalID, unitID uint) string {
	return fmt.Sprintf(`{"draft_task":{"goal_id":%d,"title":"下書き","content":"内容",`+
		`"priority":4,"due_date":"2026-12-20","memo":"メモ","unit_ids":[%d]}}`, goalID, unitID)
}

// draftTaskServer は、下書きタスクを1件作成した状態のサーバーです。
type draftTaskServer struct {
	goalServer
	path         string
	goalID, unit uint
}

func newDraftTaskServer(t *testing.T) draftTaskServer {
	t.Helper()

	testdb.CreateTables(t, testdb.Open(t), testdb.DraftTaskUnits)

	s := draftTaskServer{goalServer: newGoalServer(t)}
	_, s.goalID = s.createGoal(t)
	subject := testdb.Insert(t, s.tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, s.tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	s.unit = testdb.Insert(t, s.tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "方程式"})

	w := s.request(http.MethodPost, studentDraftTasksPath,
		draftTaskBodyJSON(s.goalID, s.unit), s.token)
	requireCode(t, w, http.StatusCreated)
	var id uint
	if err := json.Unmarshal(w.Body.Bytes(), &id); err != nil {
		t.Fatalf("識別子の解析に失敗しました: %v（%s）", err, w.Body.String())
	}
	s.path = fmt.Sprintf("%s/%d", studentDraftTasksPath, id)

	return s
}

func TestDraftTaskFlow(t *testing.T) {
	t.Run("作成して取得", assertDraftTaskCreatedAndShown)
	t.Run("認証とロール", assertDraftTaskRejectsOthers)
	t.Run("他の生徒の下書き", assertOthersDraftTaskNotFound)
	t.Run("他の生徒の目標", assertOthersGoalRejectedForDraftTask)
}

func assertDraftTaskCreatedAndShown(t *testing.T) {
	s := newDraftTaskServer(t)

	s.requireBody(t, s.path, `"title":"下書き"`, `"priority":"high"`, `"status":"not_started"`,
		`"due_date":"2026/12/20"`, `"unit_name":"方程式"`, `"level_name":"標準"`)
}

func assertDraftTaskRejectsOthers(t *testing.T) {
	s := newDraftTaskServer(t)
	cases := func(status int) []expectation {
		endpoints := draftTaskEndpoints(s.path, draftTaskBodyJSON(s.goalID, s.unit))
		for i := range endpoints {
			endpoints[i].want = status
		}

		return endpoints
	}

	s.expect(t, "", cases(http.StatusUnauthorized))

	admin, err := user.RoleName(user.RoleAdmin)
	if err != nil {
		t.Fatalf("RoleName() error = %v", err)
	}
	for _, role := range []int{teacherRole, int(admin)} {
		_, email := s.account(t, role)
		s.expect(t, s.login(t, email), cases(http.StatusForbidden))
	}
}

func assertOthersDraftTaskNotFound(t *testing.T) {
	s := newDraftTaskServer(t)
	_, email := s.account(t, studentRole)

	s.expect(t, s.login(t, email), []expectation{
		{http.MethodGet, s.path, "", http.StatusNotFound},
	})
}

func assertOthersGoalRejectedForDraftTask(t *testing.T) {
	s := newDraftTaskServer(t)
	_, email := s.account(t, studentRole)

	s.expect(t, s.login(t, email), []expectation{
		{http.MethodPost, studentDraftTasksPath, draftTaskBodyJSON(s.goalID, s.unit),
			http.StatusUnprocessableEntity},
	})
}

// unitServer は、単元1件が紐づくタスクを持つサーバーです。
type unitServer struct {
	taskServer
	courseID uint
	unitPath string
}

func newUnitServer(t *testing.T) unitServer {
	t.Helper()

	s := unitServer{taskServer: newTaskServer(t)}
	err := s.tx.Raw("SELECT course_id FROM units WHERE id = ?", s.unit).Scan(&s.courseID).Error
	if err != nil {
		t.Fatalf("コースの取得に失敗しました: %v", err)
	}
	s.unitPath = fmt.Sprintf("%s/units/%d", s.taskPath, s.unit)

	return s
}

// getObject は、200 の本文をオブジェクトとして返します。
func (s unitServer) getObject(t *testing.T, path string) map[string]any {
	t.Helper()

	w := s.request(http.MethodGet, path, "", s.token)
	requireCode(t, w, http.StatusOK)

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("本文の解析に失敗しました: %v（%s）", err, w.Body.String())
	}

	return body
}

// wantUnit は、単元の詳細の本文として期待する値です。
func (s unitServer) wantUnit() map[string]any {
	return map[string]any{
		"id": float64(s.unit), "course_id": float64(s.courseID), "unit_name": "方程式",
		"course": map[string]any{
			"id": float64(s.courseID), "level_number": float64(1), "level_name": "標準",
		},
	}
}

// requireNotFound は、GET が404になり、本文が message だけを返すことを確かめます。
func (s unitServer) requireNotFound(t *testing.T, path, token, message string) {
	t.Helper()

	w := s.request(http.MethodGet, path, "", token)
	want := `{"errors":["` + message + `"]}`
	if w.Code != http.StatusNotFound || w.Body.String() != want {
		t.Errorf("GET %s: status = %d, body = %s, want 404, %s", path, w.Code, w.Body.String(), want)
	}
}

// softDelete は、単元とコースを論理削除します。
func (s unitServer) softDelete(t *testing.T) {
	t.Helper()

	now := time.Now().UTC()
	for table, id := range map[string]uint{"units": s.unit, "courses": s.courseID} {
		if err := s.tx.Table(table).Where("id = ?", id).Update("deleted_at", now).Error; err != nil {
			t.Fatalf("%s の論理削除に失敗しました: %v", table, err)
		}
	}
}

func TestStudentUnit(t *testing.T) {
	t.Run("ルート", assertUnitRoutes)
	t.Run("取得", assertUnitShown)
	t.Run("論理削除済み", assertDeletedUnitShown)
	t.Run("認可", assertUnitAuthorization)
	t.Run("他の生徒", assertOthersUnitNotFound)
	t.Run("紐づかない単元", assertUnlinkedUnitNotFound)
	t.Run("レスポンスの違い", assertUnitResponseDifference)
}

func assertUnitRoutes(t *testing.T) {
	router := newOfflineRouter(t, slog.New(slog.DiscardHandler))

	var got []string
	for _, r := range router.Routes() {
		if r.Path == studentCoursesPath || strings.HasPrefix(r.Path, studentTasksPath+"/:id/units") {
			got = append(got, r.Method+" "+r.Path)
		}
	}
	slices.Sort(got)
	const unit = studentTasksPath + "/:id/units/:unit_id"
	want := []string{
		"GET " + studentCoursesPath,
		"GET " + unit,
		"GET " + unit + "/confirmation",
		"GET " + unit + "/questions",
		"PATCH " + unit + "/answers",
		"PATCH " + unit + "/study_logs/:study_log_id",
		"POST " + unit + "/answers",
		"POST " + unit + "/study_logs",
	}
	if !slices.Equal(got, want) {
		t.Errorf("routes = %v, want %v", got, want)
	}
}

func assertUnitShown(t *testing.T) {
	s := newUnitServer(t)

	if got := s.getObject(t, s.unitPath); !reflect.DeepEqual(got, s.wantUnit()) {
		t.Errorf("body = %v, want %v", got, s.wantUnit())
	}
}

func assertDeletedUnitShown(t *testing.T) {
	s := newUnitServer(t)
	s.softDelete(t)

	if got := s.getObject(t, s.unitPath); !reflect.DeepEqual(got, s.wantUnit()) {
		t.Errorf("body = %v, want %v", got, s.wantUnit())
	}
}

func assertUnitAuthorization(t *testing.T) {
	s := newUnitServer(t)
	s.expect(t, "", []expectation{{http.MethodGet, s.unitPath, "", http.StatusUnauthorized}})

	name, err := user.RoleName(user.RoleAdmin)
	if err != nil {
		t.Fatalf("RoleName() error = %v", err)
	}
	for _, role := range []int{teacherRole, int(name)} {
		_, email := s.account(t, role)
		s.expect(t, s.login(t, email), []expectation{
			{http.MethodGet, s.unitPath, "", http.StatusForbidden},
		})
	}
}

func assertOthersUnitNotFound(t *testing.T) {
	s := newUnitServer(t)
	_, email := s.account(t, studentRole)

	s.requireNotFound(t, s.unitPath, s.login(t, email), "タスクが見つかりません")
}

func assertUnlinkedUnitNotFound(t *testing.T) {
	s := newUnitServer(t)
	unlinked := testdb.Insert(t, s.tx, testdb.Units,
		map[string]any{"course_id": s.courseID, "unit_name": "図形"})

	path := fmt.Sprintf("%s/units/%d", s.taskPath, unlinked)
	s.requireNotFound(t, path, s.token, "単元が見つかりません")
}

func assertUnitResponseDifference(t *testing.T) {
	s := newUnitServer(t)

	w := s.request(http.MethodGet, studentCoursesPath, "", s.token)
	requireCode(t, w, http.StatusOK)
	var courses []struct {
		Units []map[string]any `json:"units"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &courses); err != nil {
		t.Fatalf("本文の解析に失敗しました: %v（%s）", err, w.Body.String())
	}
	var listed map[string]any
	for _, c := range courses {
		for _, u := range c.Units {
			if u["id"] == float64(s.unit) {
				listed = u
			}
		}
	}

	detail := s.getObject(t, s.unitPath)
	for _, key := range []string{"deleted_at", "created_at", "updated_at"} {
		if _, ok := listed[key]; !ok {
			t.Errorf("コース一覧の単元 = %v, want %s を含む", listed, key)
		}
		if _, ok := detail[key]; ok {
			t.Errorf("単元の詳細 = %v, want %s を含まない", detail, key)
		}
	}
}
