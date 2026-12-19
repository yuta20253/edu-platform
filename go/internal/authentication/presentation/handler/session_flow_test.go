package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const (
	flowPassword  = "secret123"
	flowSecretKey = "flow-test-secret-key"
	teacherRole   = 2
)

// flowEnv は、実際のRepository（テスト用DB）・JWT・AuthMiddleware でつないだルーターと、
// そこに登録したアカウントです。他Contextの参照手段（ProfileReaderなど）だけ偽物です。
type flowEnv struct {
	router    *gin.Engine
	tx        *gorm.DB
	accountID uint
	email     string
}

// newFlowEnv は、教員のアカウントを1件作り、ログイン・me・ログアウトのルートを用意します。
// me・ログアウトは AuthMiddleware の内側に置き、VerifyAccessTokenUseCase を直接渡します。
func newFlowEnv(t *testing.T) *flowEnv {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Users)

	tx := testdb.Begin(t, db)
	roleID := findOrInsertTeacherRole(t, tx)

	hash, err := security.NewBcryptPasswordHasher().Hash(flowPassword)
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}

	suffix := testdb.Unique(t)
	env := &flowEnv{tx: tx, email: "flow" + suffix + "@example.com"}
	env.accountID = testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": env.email, "encrypted_password": hash, "jti": "jti-" + suffix, "user_role_id": roleID,
	})

	env.router = newFlowRouter(tx)

	return env
}

func newFlowRouter(db *gorm.DB) *gin.Engine {
	accounts := gormrepo.NewAccountRepository(db)
	roles := gormrepo.NewUserRoleRepository(db)
	issuer := security.NewJWTTokenIssuer(flowSecretKey)
	assembler := newAssembler()

	login := usecase.NewLoginUseCase(
		accounts, roles, service.NewCredentialVerificationService(security.NewBcryptPasswordHasher()),
		issuer, assembler,
	)
	logout := usecase.NewLogoutUseCase(
		accounts, security.NewSecureTokenGenerator(), gormtx.NewTransactionManager(db),
	)
	getCurrentUser := usecase.NewGetCurrentUserUseCase(accounts, roles, assembler)
	verify := usecase.NewVerifyAccessTokenUseCase(
		accounts, roles, security.NewJWTTokenVerifier(flowSecretKey),
	)

	session := handler.NewSessionHandler(login, logout, false)
	me := handler.NewCurrentUserHandler(getCurrentUser)

	router := newTestEngine()
	router.POST(loginPath, session.Login)

	authenticated := router.Group("", middleware.AuthMiddleware(verifyFunc(verify)))
	authenticated.GET(currentUserPath, me.GetCurrentUser)
	authenticated.DELETE(logoutPath, session.Logout)

	return router
}

// verifyFunc は、VerifyAccessTokenUseCase を AuthMiddleware の VerifyFunc にします。
func verifyFunc(verify *usecase.VerifyAccessTokenUseCase) middleware.VerifyFunc {
	return func(ctx context.Context, token string) (currentuser.User, bool, error) {
		result, err := verify.Execute(ctx, dto.VerifyAccessTokenQuery{Token: token})
		if err != nil || !result.Valid {
			return currentuser.User{}, false, err
		}

		return currentuser.User{AccountID: result.AccountID, Role: result.RoleName}, true, nil
	}
}

// findOrInsertTeacherRole は、user_roles.name が一意なため、既にある教員のロールはそのIDを返します。
func findOrInsertTeacherRole(t *testing.T, tx *gorm.DB) uint {
	t.Helper()

	var ids []uint
	if err := tx.Raw("SELECT id FROM user_roles WHERE name = ?", teacherRole).Scan(&ids).Error; err != nil {
		t.Fatalf("ロールの検索に失敗しました: %v", err)
	}
	if len(ids) > 0 {
		return ids[0]
	}

	return testdb.Insert(t, tx, testdb.UserRoles, map[string]any{"name": teacherRole})
}

// login は、このアカウントでログインし、レスポンスを返します。
func (e *flowEnv) login(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()

	body := `{"email":"` + e.email + `","password":"` + flowPassword + `"}`
	w := do(e.router, http.MethodPost, loginPath, body)

	if w.Code != http.StatusOK {
		t.Fatalf("login status = %d, want 200（%s）", w.Code, w.Body.String())
	}

	return w
}

// loginToken は、ログインして access_token の Cookie の値を返します。
func (e *flowEnv) loginToken(t *testing.T) string {
	t.Helper()

	c := accessTokenCookie(e.login(t))
	if c == nil || c.Value == "" {
		t.Fatal("ログインのレスポンスに access_token の Cookie が無い")
	}

	return c.Value
}

// request は、access_token の Cookie を付けて（token が空なら付けずに）リクエストします。
func (e *flowEnv) request(method, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if token != "" {
		req.AddCookie(&http.Cookie{Name: "access_token", Value: token})
	}

	w := httptest.NewRecorder()
	e.router.ServeHTTP(w, req)

	return w
}

func requireStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
	t.Helper()

	if w.Code != want {
		t.Fatalf("status = %d, want %d（%s）", w.Code, want, w.Body.String())
	}
}

func TestSessionFlow(t *testing.T) {
	t.Run("ログイン・me・ログアウトの一連の流れ", testFlowLoginMeLogout)
	t.Run("ログインで得たトークンでmeが200", testFlowLoginTokenAuthorizesMe)
	t.Run("ログアウト後の同じトークンで401", testFlowLogoutRevokesToken)
	t.Run("退会済みアカウントのトークンで401", testFlowDeletedAccountToken)
	t.Run("トークンが無いと401", testFlowWithoutToken)
}

// ログイン・me・ログアウトの一連の流れ
func testFlowLoginMeLogout(t *testing.T) {
	env := newFlowEnv(t)

	token := env.loginToken(t)

	me := env.request(http.MethodGet, currentUserPath, token)
	requireStatus(t, me, http.StatusOK)

	logout := env.request(http.MethodDelete, logoutPath, token)
	requireStatus(t, logout, http.StatusOK)

	if got := decode(t, logout)["message"]; got != "ログアウトしました。" {
		t.Errorf("message = %v, want ログアウトしました。", got)
	}

	afterLogout := env.request(http.MethodGet, currentUserPath, token)
	requireStatus(t, afterLogout, http.StatusUnauthorized)

	// ログアウトで失効するのはそれ以前のトークンだけで、再ログインすればまた使える
	again := env.request(http.MethodGet, currentUserPath, env.loginToken(t))
	requireStatus(t, again, http.StatusOK)
}

// ログインで得たトークンでmeが200
func testFlowLoginTokenAuthorizesMe(t *testing.T) {
	env := newFlowEnv(t)

	login := env.login(t)
	user, _ := decode(t, login)["user"].(map[string]any)
	if user["id"] != float64(env.accountID) {
		t.Errorf("login user.id = %v, want %d", user["id"], env.accountID)
	}

	me := env.request(http.MethodGet, currentUserPath, accessTokenCookie(login).Value)

	requireStatus(t, me, http.StatusOK)

	meUser, _ := decode(t, me)["user"].(map[string]any)
	role, _ := meUser["user_role"].(map[string]any)
	if meUser["id"] != float64(env.accountID) || meUser["email"] != env.email ||
		role["name"] != "teacher" {
		t.Errorf("me user = %v, want ログインしたアカウントの教員の情報", meUser)
	}
}

// ログアウト後の同じトークンで401
func testFlowLogoutRevokesToken(t *testing.T) {
	env := newFlowEnv(t)
	token := env.loginToken(t)

	requireStatus(t, env.request(http.MethodDelete, logoutPath, token), http.StatusOK)

	for _, path := range []struct{ method, path string }{
		{http.MethodGet, currentUserPath}, {http.MethodDelete, logoutPath},
	} {
		w := env.request(path.method, path.path, token)

		requireStatus(t, w, http.StatusUnauthorized)

		if got := errorMessages(t, w); !reflect.DeepEqual(got, []string{unauthenticatedMsg}) {
			t.Errorf("%s %s errors = %v, want [%s]", path.method, path.path, got, unauthenticatedMsg)
		}
	}
}

// 退会済みアカウントのトークンで401
func testFlowDeletedAccountToken(t *testing.T) {
	env := newFlowEnv(t)
	token := env.loginToken(t)

	if err := env.tx.Exec("UPDATE users SET deleted_at = NOW() WHERE id = ?", env.accountID).Error; err != nil {
		t.Fatalf("退会の更新に失敗しました: %v", err)
	}

	w := env.request(http.MethodGet, currentUserPath, token)

	requireStatus(t, w, http.StatusUnauthorized)
}

// トークンが無いと401
func testFlowWithoutToken(t *testing.T) {
	env := newFlowEnv(t)

	w := env.request(http.MethodGet, currentUserPath, "")

	requireStatus(t, w, http.StatusUnauthorized)

	if body := w.Body.String(); body != `{"errors":["ログインしてください"]}` {
		t.Errorf("body = %q, want {\"errors\":[\"ログインしてください\"]}", body)
	}
}
