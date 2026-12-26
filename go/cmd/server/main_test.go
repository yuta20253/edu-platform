package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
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

	"github.com/yuta20253/edu-platform/go/internal/authentication"
	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/profile"
	"github.com/yuta20253/edu-platform/go/internal/shared/config"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/password"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission"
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

func TestNewRouter_Routes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// ルート登録の検証はDBを使わないため、dbにnilを渡す
	router := newRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)

	var got []string
	for _, r := range router.Routes() {
		got = append(got, r.Method+" "+r.Path)
	}
	slices.Sort(got)

	want := []string{
		"GET /api/v1/addresses",
		"GET /api/v1/high_schools",
		"GET /api/v1/high_schools/:id/grades",
		"GET /api/v1/prefectures",
	}
	if !slices.Equal(got, want) {
		t.Errorf("routes = %v, want %v", got, want)
	}
}

func TestNewRouter_AddressesRejectsAllRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := newRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), nil)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/addresses?prefecture_id=1", nil))

	const wantBody = `{"errors":["ログインしてください"]}`
	if w.Code != http.StatusUnauthorized || w.Body.String() != wantBody {
		t.Errorf("status = %d, body = %q, want %d, %q",
			w.Code, w.Body.String(), http.StatusUnauthorized, wantBody)
	}
}

func TestNewRouter_AccessLog(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var buf bytes.Buffer

	router := newRouter(slog.New(slog.NewTextHandler(&buf, nil)), nil)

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
	_, err := unimplementedTokenIssuer{}.IssueInvitationToken(t.Context(), 1)
	if !errors.Is(err, errNotImplemented) {
		t.Errorf("IssueInvitationToken() error = %v, want %v", err, errNotImplemented)
	}

	_, err = unimplementedSchoolCodeReader{}.FindSchoolCode(t.Context(), 1)
	if !errors.Is(err, errNotImplemented) {
		t.Errorf("FindSchoolCode() error = %v, want %v", err, errNotImplemented)
	}
}

func TestNewJobHandlers(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	// ハンドラの登録のみを確認するため、DBに接続しない（payloadの解析はDBより前に行われる）
	cfg := &config.Config{FrontendURL: "http://front"}
	handlers := newJobHandlers(newUserContext(nil, logger, cfg))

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

var testPasswordHash = sync.OnceValues(func() (string, error) { return password.Hash(testPassword) })

// testServer は、テスト用のトランザクション上に組み立てたルーターと、そこに用意した高校・学年です。
type testServer struct {
	router   *gin.Engine
	tx       *gorm.DB
	authCtx  *authentication.Context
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
		AppEnv: appEnv, FrontendURL: "http://front",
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

func assembleTestServer(t *testing.T, s *testServer, cfg *config.Config) {
	t.Helper()

	logger := slog.New(slog.DiscardHandler)
	masterCtx := masterdata.NewContext(s.tx, logger)
	userCtx := user.NewContext(s.tx, logger, nil, nil, "")
	permissions := teacherpermission.NewContext(s.tx, userCtx, masterCtx)

	authCtx, err := authentication.NewContext(
		s.tx, cfg, logger, profile.NewContext(s.tx, masterCtx, nil), masterCtx,
		newTeacherPermissionReader(permissions),
	)
	if err != nil {
		t.Fatalf("NewContext() error = %v", err)
	}

	s.authCtx = authCtx
	s.router = gin.New()
	s.router.Use(middleware.ErrorHandler(logger))
	authCtx.RegisterRoutes(s.router.Group("/api/v1"),
		middleware.AuthMiddleware(authCtx.VerifyAccessToken))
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

func TestServer_Routes(t *testing.T) {
	s := newTestServer(t, "")

	assertRoutes(t, s.router, []string{
		"POST /api/v1/user/login",
		"DELETE /api/v1/user/logout",
		"GET /api/v1/me",
		"POST /api/v1/student/signup",
		"POST /api/v1/teacher/signup",
		"POST /api/v1/admin/signup",
		"POST /api/v1/password/reset/request",
		"PATCH /api/v1/password/reset",
		"POST /api/v1/password/verify",
	})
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
	t.Run("招待トークンの発行", assertPasswordSetupToken)
	t.Run("ユーザー情報一式の取得", assertGetCurrentUser)
}

func assertPasswordSetupToken(t *testing.T) {
	s := newTestServer(t, "")
	id, _ := s.account(t, teacherRole)

	token, err := s.authCtx.IssuePasswordSetupToken(t.Context(), id)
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

	got, err := s.authCtx.GetCurrentUser(t.Context(), id)
	if err != nil {
		t.Fatalf("GetCurrentUser() error = %v", err)
	}

	var (
		school     *authentication.HighSchoolSummary        = got.HighSchool
		grade      *authentication.GradeSummary             = got.Grade
		permission *authentication.TeacherPermissionSummary = got.TeacherPermission
		summary    authentication.ProfileSummary            = got.Profile
		address    *authentication.AddressView              = summary.Address
	)

	if got.AccountID != id || got.Email != email || summary.Name != "山田太郎" || address != nil {
		t.Errorf("GetCurrentUser() = %+v, want アカウント%dの情報", got, id)
	}

	if school == nil || school.ID != s.schoolID || grade == nil || grade.ID != s.gradeID {
		t.Errorf("所属 = %+v, %+v, want 高校%d・学年%d", school, grade, s.schoolID, s.gradeID)
	}

	if permission == nil || permission.GradeScope != "all_grades" || !permission.ManageOtherTeachers {
		t.Errorf("TeacherPermission = %+v, want all_grades・true", permission)
	}
}
