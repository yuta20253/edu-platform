package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
)

const (
	loginPath          = "/api/v1/user/login"
	logoutPath         = "/api/v1/user/logout"
	unauthLogoutPath   = "/unauthenticated/logout"
	currentUserPath    = "/api/v1/me"
	unauthCurrentPath  = "/unauthenticated/me"
	loginFailureBody   = `{"errors":["メールアドレスまたはパスワードが違います"]}`
	unauthenticatedMsg = "ログインしてください"
	teacherRoleID      = 2
)

// fakeAccountRepo は repository.AccountRepository の偽物です。使わない操作は零値を返します。
type fakeAccountRepo struct {
	account *entity.Account
	// findErr が非nilなら、FindByID・FindByEmail がこのエラーを返します。
	findErr error
	// updateErr が非nilなら、UpdateJTI がこのエラーを返します。
	updateErr error

	findByEmailCalls int
	findByIDCalls    int
	updateCalls      int
	updatedID        uint
}

func (f *fakeAccountRepo) FindByID(context.Context, uint) (*entity.Account, error) {
	f.findByIDCalls++

	if f.findErr != nil {
		return nil, f.findErr
	}

	return f.account, nil
}

func (f *fakeAccountRepo) FindByEmail(context.Context, valueobject.Email) (*entity.Account, error) {
	f.findByEmailCalls++

	if f.findErr != nil {
		return nil, f.findErr
	}

	return f.account, nil
}

func (*fakeAccountRepo) FindByResetToken(context.Context, string) (*entity.Account, error) {
	return nil, nil
}

func (*fakeAccountRepo) FindByStudentNumber(context.Context, string) (*entity.Account, error) {
	return nil, nil
}

func (*fakeAccountRepo) Create(
	context.Context, repository.CreateAccountParams,
) (*entity.Account, error) {
	return nil, nil
}

func (*fakeAccountRepo) ActivateProvisionalAccount(
	context.Context, uint, repository.ActivateAccountParams,
) error {
	return nil
}

func (f *fakeAccountRepo) UpdateJTI(_ context.Context, accountID uint, _ string) error {
	f.updateCalls++
	f.updatedID = accountID

	return f.updateErr
}

func (*fakeAccountRepo) SaveResetToken(context.Context, uint, string, time.Time) error {
	return nil
}

func (*fakeAccountRepo) UpdatePasswordAndConsumeResetToken(
	context.Context, uint, string, string, bool,
) (bool, error) {
	return false, nil
}

// fakeRoleRepo は repository.UserRoleRepository の偽物です。names に無いIDは found == false です。
type fakeRoleRepo struct {
	names map[uint]string
}

func (*fakeRoleRepo) FindByName(context.Context, string) (uint, bool, error) {
	return 0, false, nil
}

func (f *fakeRoleRepo) FindByID(_ context.Context, id uint) (string, bool, error) {
	name, found := f.names[id]

	return name, found, nil
}

// fakeHasher は service.PasswordHasher の偽物です。ハッシュは "hashed:" + 平文 です。
type fakeHasher struct{}

func (fakeHasher) Hash(raw string) (string, error) { return "hashed:" + raw, nil }

func (fakeHasher) Verify(hash, raw string) (bool, error) { return hash == "hashed:"+raw, nil }

// fakeIssuer は usecase.TokenIssuer の偽物です。
type fakeIssuer struct {
	expiresAt time.Time
}

func (f *fakeIssuer) Issue(context.Context, uint, string) (string, time.Time, error) {
	return "signed-token", f.expiresAt, nil
}

type fakeJTIGenerator struct{}

func (fakeJTIGenerator) Generate() (string, error) { return "new-jti", nil }

// fakeTransactionManager は transaction.TransactionManager の偽物です。
type fakeTransactionManager struct{}

func (fakeTransactionManager) WithinTransaction(
	ctx context.Context, fn func(ctx context.Context) error,
) error {
	return fn(ctx)
}

// fakeHighSchools・fakeGrades・fakeProfiles・fakeTeacherPermissions は、
// UserDetailAssembler が使う他Contextの参照手段の偽物です。
type fakeHighSchools struct{}

func (fakeHighSchools) ExistsHighSchool(context.Context, uint) (bool, error) { return true, nil }

func (fakeHighSchools) FindHighSchoolByID(
	context.Context, uint,
) (application.HighSchoolSummary, bool, error) {
	return application.HighSchoolSummary{}, false, nil
}

type fakeGrades struct{}

func (fakeGrades) ExistsGradeInHighSchool(context.Context, uint, uint) (bool, error) {
	return true, nil
}

func (fakeGrades) FindGradeByID(context.Context, uint) (application.GradeSummary, bool, error) {
	return application.GradeSummary{}, false, nil
}

type fakeProfiles struct{}

func (fakeProfiles) FindProfileSummary(context.Context, uint) (application.ProfileSummary, error) {
	return application.ProfileSummary{Name: "山田太郎", NameKana: "ヤマダタロウ"}, nil
}

type fakeTeacherPermissions struct{}

func (fakeTeacherPermissions) FindTeacherPermission(
	context.Context, uint,
) (*application.TeacherPermissionSummary, error) {
	return nil, nil
}

func newAssembler() *usecase.UserDetailAssembler {
	return usecase.NewUserDetailAssembler(
		fakeHighSchools{}, fakeGrades{}, fakeProfiles{}, fakeTeacherPermissions{},
	)
}

// newTeacherAccount は、パスワードが secret123 の教員（アカウント7）を返します。
func newTeacherAccount(t *testing.T) *entity.Account {
	t.Helper()

	email, err := valueobject.NewEmail("taro@example.com")
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}

	account, err := entity.NewAccount(entity.NewAccountInput{
		ID: 7, Email: email, PasswordHash: "hashed:secret123",
		UserRoleID: teacherRoleID, JTI: "jti-current",
	})
	if err != nil {
		t.Fatalf("NewAccount() error = %v", err)
	}

	return account
}

// newTestEngine は、ErrorHandler を登録したルーターを返します。
func newTestEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	engine.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))

	return engine
}

// asUser は、ログイン中のユーザーが current user に入った状態にするMiddlewareです。
func asUser(accountID uint, role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := currentuser.User{AccountID: accountID, Role: role}
		c.Request = c.Request.WithContext(currentuser.WithUser(c.Request.Context(), user))
		c.Next()
	}
}

// sessionEnv は、SessionHandler とその依存の偽物、ルーターです。
type sessionEnv struct {
	router   *gin.Engine
	accounts *fakeAccountRepo
	roles    *fakeRoleRepo
	issuer   *fakeIssuer
}

// newSessionEnv は、アカウント7（教員）のログイン・ログアウトを扱うルーターを用意します。
// ログアウトは、/api/v1/user/logout が認証済み、/unauthenticated/logout が認証Middlewareを通らない状態です。
func newSessionEnv(t *testing.T, secureCookie bool) *sessionEnv {
	t.Helper()

	env := &sessionEnv{
		accounts: &fakeAccountRepo{account: newTeacherAccount(t)},
		roles:    &fakeRoleRepo{names: map[uint]string{teacherRoleID: valueobject.RoleNameTeacher}},
		issuer:   &fakeIssuer{expiresAt: time.Now().Add(24 * time.Hour)},
	}

	login := usecase.NewLoginUseCase(
		env.accounts, env.roles, service.NewCredentialVerificationService(fakeHasher{}),
		env.issuer, newAssembler(),
	)
	logout := usecase.NewLogoutUseCase(env.accounts, fakeJTIGenerator{}, fakeTransactionManager{})
	h := handler.NewSessionHandler(login, logout, secureCookie)

	env.router = newTestEngine()
	env.router.POST(loginPath, h.Login)
	env.router.DELETE(logoutPath, asUser(7, valueobject.RoleNameTeacher), h.Logout)
	env.router.DELETE(unauthLogoutPath, h.Logout)

	return env
}

func do(router *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	return w
}

func decode(t *testing.T, w *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var m map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatalf("レスポンスがJSONでない: %v（%q）", err, w.Body.String())
	}

	return m
}

// errorMessages は、レスポンスの errors 配列を文字列の配列で返します。
func errorMessages(t *testing.T, w *httptest.ResponseRecorder) []string {
	t.Helper()

	raw, _ := decode(t, w)["errors"].([]any)
	msgs := make([]string, 0, len(raw))

	for _, v := range raw {
		s, _ := v.(string)
		msgs = append(msgs, s)
	}

	return msgs
}

// accessTokenCookie は、レスポンスの Set-Cookie から access_token を返します。無ければ nil です。
func accessTokenCookie(w *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == "access_token" {
			return c
		}
	}

	return nil
}

const validLoginBody = `{"email":"taro@example.com","password":"secret123"}`

func TestSessionHandler_Login(t *testing.T) {
	t.Run("正常系", testLoginSuccess)
	t.Run("Cookieの属性", testLoginCookieAttributes)
	t.Run("secureCookieがtrueのときSecureが付く", testLoginSecureCookieTrue)
	t.Run("secureCookieがfalseのときSecureが付かない", testLoginSecureCookieFalse)
	t.Run("不正な資格情報で401", testLoginInvalidCredentials)
	t.Run("メール形式", testLoginEmailFormat)
	t.Run("メール・パスワード未入力で422", testLoginRequiredFields)
	t.Run("メール未入力と形式不正のメッセージ", testLoginValidationMessages)
	t.Run("本文の型や空に対する入力エラー", testLoginLooseBody)
	t.Run("空白だけの値の扱い", testLoginBlankValues)
}

// 正常系
func testLoginSuccess(t *testing.T) {
	env := newSessionEnv(t, false)

	w := do(env.router, http.MethodPost, loginPath, validLoginBody)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}

	body := decode(t, w)
	if len(body) != 1 {
		t.Errorf("レスポンスのキー = %v, want user だけ", body)
	}

	user, _ := body["user"].(map[string]any)
	role, _ := user["user_role"].(map[string]any)
	if user["id"] != float64(7) || user["email"] != "taro@example.com" || user["name"] != "山田太郎" ||
		role["name"] != valueobject.RoleNameTeacher {
		t.Errorf("user = %v, want アカウント7の教員の情報", user)
	}

	if c := accessTokenCookie(w); c == nil || c.Value != "signed-token" {
		t.Errorf("access_token の Cookie = %v, want 発行したトークン", c)
	}
}

// Cookieの属性
func testLoginCookieAttributes(t *testing.T) {
	env := newSessionEnv(t, false)

	w := do(env.router, http.MethodPost, loginPath, validLoginBody)

	c := accessTokenCookie(w)
	if c == nil {
		t.Fatal("access_token の Cookie が無い")
	}

	if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
		t.Errorf("Cookie = HttpOnly %v・SameSite %v・Path %q, want true・Lax・/",
			c.HttpOnly, c.SameSite, c.Path)
	}

	// Set-Cookie の Expires は秒単位
	if want := env.issuer.expiresAt.Truncate(time.Second); !c.Expires.Equal(want) {
		t.Errorf("Expires = %v, want %v（発行から1日）", c.Expires, want)
	}
}

// secureCookieがtrueのときSecureが付く
func testLoginSecureCookieTrue(t *testing.T) {
	env := newSessionEnv(t, true)

	w := do(env.router, http.MethodPost, loginPath, validLoginBody)

	if c := accessTokenCookie(w); c == nil || !c.Secure {
		t.Errorf("Cookie = %v, want Secure が付く", c)
	}
}

// secureCookieがfalseのときSecureが付かない
func testLoginSecureCookieFalse(t *testing.T) {
	env := newSessionEnv(t, false)

	w := do(env.router, http.MethodPost, loginPath, validLoginBody)

	if c := accessTokenCookie(w); c == nil || c.Secure {
		t.Errorf("Cookie = %v, want Secure が付かない", c)
	}
}

// 不正な資格情報で401
func testLoginInvalidCredentials(t *testing.T) {
	tests := []struct {
		name  string
		setup func(env *sessionEnv)
		body  string
	}{
		{
			"パスワード不一致", func(*sessionEnv) {},
			`{"email":"taro@example.com","password":"wrong-password"}`,
		},
		{
			"メールアドレス不存在・退会済み",
			func(env *sessionEnv) { env.accounts.findErr = domainerrors.ErrAccountNotFound },
			validLoginBody,
		},
		{
			"guardianロール",
			func(env *sessionEnv) { env.roles.names = map[uint]string{} },
			validLoginBody,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newSessionEnv(t, false)
			tt.setup(env)

			w := do(env.router, http.MethodPost, loginPath, tt.body)

			if w.Code != http.StatusUnauthorized || w.Body.String() != loginFailureBody {
				t.Errorf("status = %d, body = %q, want 401, %q", w.Code, w.Body.String(), loginFailureBody)
			}
			if c := accessTokenCookie(w); c != nil {
				t.Errorf("Cookie = %v, want 設定しない", c)
			}
		})
	}
}

// メール形式
func testLoginEmailFormat(t *testing.T) {
	tests := []struct {
		email      string
		wantStatus int
	}{
		{"a@b", http.StatusOK},
		{"user@localhost", http.StatusOK},
		{".a@b.com", http.StatusOK},
		{"a.@b.com", http.StatusOK},
		{"a+tag@example.co.jp", http.StatusOK},
		{"日本語@example.com", http.StatusUnprocessableEntity},
		{`"a b"@example.com`, http.StatusUnprocessableEntity},
		{"", http.StatusUnprocessableEntity},
		{"a@@b.com", http.StatusUnprocessableEntity},
		{"no-at-mark", http.StatusUnprocessableEntity},
		{"a@-b.com", http.StatusUnprocessableEntity},
		{" a@b.com", http.StatusUnprocessableEntity},
	}

	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			env := newSessionEnv(t, false)
			body, _ := json.Marshal(map[string]string{"email": tt.email, "password": "secret123"})

			w := do(env.router, http.MethodPost, loginPath, string(body))

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d（%s）", w.Code, tt.wantStatus, w.Body.String())
			}
			if tt.wantStatus == http.StatusUnprocessableEntity && env.accounts.findByEmailCalls != 0 {
				t.Error("形式エラーなのにLoginUseCaseが呼ばれた")
			}
		})
	}
}

// メール・パスワード未入力で422
func testLoginRequiredFields(t *testing.T) {
	tests := []struct{ name, body string }{
		{"どちらも未入力", `{}`},
		{"メールアドレスのみ未入力", `{"password":"secret123"}`},
		{"パスワードのみ未入力", `{"email":"taro@example.com"}`},
		{"パスワードが空文字", `{"email":"taro@example.com","password":""}`},
		{"JSONでない", `not json`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newSessionEnv(t, false)

			w := do(env.router, http.MethodPost, loginPath, tt.body)

			if w.Code != http.StatusUnprocessableEntity {
				t.Errorf("status = %d, want 422（%s）", w.Code, w.Body.String())
			}
			if env.accounts.findByEmailCalls != 0 {
				t.Error("入力エラーなのにLoginUseCaseが呼ばれた")
			}
		})
	}
}

// メール未入力と形式不正のメッセージ
func testLoginValidationMessages(t *testing.T) {
	const (
		emailBlank   = "メールアドレスを入力してください"
		emailInvalid = "メールアドレスが不正です"
		passBlank    = "パスワードを入力してください"
	)

	tests := []struct {
		name string
		body string
		want []string
	}{
		{"メールアドレス未入力は両方", `{"password":"secret123"}`, []string{emailBlank, emailInvalid}},
		{"形式不正は不正のみ", `{"email":"no-at-mark","password":"secret123"}`, []string{emailInvalid}},
		{"パスワード未入力", `{"email":"taro@example.com"}`, []string{passBlank}},
		{
			"メールアドレスの形式不正とパスワード未入力", `{"email":"no-at-mark"}`,
			[]string{emailInvalid, passBlank},
		},
		{"すべて未入力", `{}`, []string{emailBlank, emailInvalid, passBlank}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newSessionEnv(t, false)

			w := do(env.router, http.MethodPost, loginPath, tt.body)

			if w.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d, want 422（%s）", w.Code, w.Body.String())
			}
			if got := errorMessages(t, w); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("errors = %v, want %v", got, tt.want)
			}
		})
	}
}

type looseBodyCase struct {
	name       string
	body       string
	wantStatus int
	want       []string
}

// looseBodyCases は、testLoginLooseBody の入力と期待です。
func looseBodyCases() []looseBodyCase {
	const (
		emailBlank   = "メールアドレスを入力してください"
		emailInvalid = "メールアドレスが不正です"
		passBlank    = "パスワードを入力してください"
	)

	return []looseBodyCase{
		{"本文が空", ``, http.StatusUnprocessableEntity, []string{emailBlank, emailInvalid, passBlank}},
		{
			"emailとpasswordのキーが無い", `{"foo":1}`, http.StatusUnprocessableEntity,
			[]string{emailBlank, emailInvalid, passBlank},
		},
		{
			"emailが数値なら文字列として不正", `{"email":123,"password":"secret123"}`,
			http.StatusUnprocessableEntity, []string{emailInvalid},
		},
		{
			"emailが真偽値なら文字列として不正", `{"email":true,"password":"secret123"}`,
			http.StatusUnprocessableEntity, []string{emailInvalid},
		},
		{
			"emailがnullなら未入力", `{"email":null,"password":"secret123"}`,
			http.StatusUnprocessableEntity, []string{emailBlank, emailInvalid},
		},
		{
			"passwordがnullなら未入力", `{"email":"taro@example.com","password":null}`,
			http.StatusUnprocessableEntity, []string{passBlank},
		},
		{
			"passwordが数値なら文字列として有効", `{"email":"taro@example.com","password":123}`,
			http.StatusUnauthorized, nil,
		},
		{"JSONとして壊れた本文", `not json`, http.StatusUnprocessableEntity, nil},
		{
			"最上位が配列なら未入力", `[1]`, http.StatusUnprocessableEntity,
			[]string{emailBlank, emailInvalid, passBlank},
		},
		{
			"最上位が文字列なら未入力", `"s"`, http.StatusUnprocessableEntity,
			[]string{emailBlank, emailInvalid, passBlank},
		},
		{
			"最上位が数値なら未入力", `1`, http.StatusUnprocessableEntity,
			[]string{emailBlank, emailInvalid, passBlank},
		},
		{
			"最上位が真偽値なら未入力", `true`, http.StatusUnprocessableEntity,
			[]string{emailBlank, emailInvalid, passBlank},
		},
	}
}

// 本文が空・キー無し・文字列以外でも、内部のエラー名を返さず入力エラーの文言にする
func testLoginLooseBody(t *testing.T) {
	for _, tt := range looseBodyCases() {
		t.Run(tt.name, func(t *testing.T) {
			env := newSessionEnv(t, false)

			w := do(env.router, http.MethodPost, loginPath, tt.body)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d（%s）", w.Code, tt.wantStatus, w.Body.String())
			}
			if tt.want != nil {
				if got := errorMessages(t, w); !reflect.DeepEqual(got, tt.want) {
					t.Errorf("errors = %v, want %v", got, tt.want)
				}
			}
			if strings.Contains(w.Body.String(), "json:") || strings.Contains(w.Body.String(), "EOF") ||
				strings.Contains(w.Body.String(), "cannot unmarshal") {
				t.Errorf("内部のエラー名が漏れている: %s", w.Body.String())
			}
		})
	}
}

// blankCases は、testLoginBlankValues の入力と期待です。
func blankCases() []looseBodyCase {
	const (
		emailBlank   = "メールアドレスを入力してください"
		emailInvalid = "メールアドレスが不正です"
		passBlank    = "パスワードを入力してください"
		validEmail   = "taro@example.com"
	)

	return []looseBodyCase{
		{
			"passwordが半角空白だけなら未入力", `{"email":"` + validEmail + `","password":"   "}`,
			http.StatusUnprocessableEntity, []string{passBlank},
		},
		{
			"passwordが全角空白だけなら未入力", `{"email":"` + validEmail + `","password":"　　"}`,
			http.StatusUnprocessableEntity, []string{passBlank},
		},
		{
			"passwordがタブだけなら未入力", `{"email":"` + validEmail + `","password":"\t\t"}`,
			http.StatusUnprocessableEntity, []string{passBlank},
		},
		{
			"emailが空白だけなら未入力と不正の両方", `{"email":"  ","password":"secret123"}`,
			http.StatusUnprocessableEntity, []string{emailBlank, emailInvalid},
		},
		{
			"emailとpasswordが空白だけならすべて返す", `{"email":" ","password":"\n"}`,
			http.StatusUnprocessableEntity, []string{emailBlank, emailInvalid, passBlank},
		},
		{
			"passwordの前後に空白があっても未入力にせず照合まで進む",
			`{"email":"` + validEmail + `","password":" pass "}`,
			http.StatusUnauthorized, nil,
		},
	}
}

// 空白だけの値は未入力として422にし、前後に空白のある値は未入力にしない
func testLoginBlankValues(t *testing.T) {
	for _, tt := range blankCases() {
		t.Run(tt.name, func(t *testing.T) {
			env := newSessionEnv(t, false)

			w := do(env.router, http.MethodPost, loginPath, tt.body)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d（%s）", w.Code, tt.wantStatus, w.Body.String())
			}
			if tt.want != nil {
				if got := errorMessages(t, w); !reflect.DeepEqual(got, tt.want) {
					t.Errorf("errors = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestSessionHandler_Logout(t *testing.T) {
	t.Run("currentuserが無いと401でUseCaseを呼ばない", testLogoutWithoutCurrentUser)
	t.Run("認証済みで200", testLogoutAuthenticated)
	t.Run("LogoutUseCaseが失敗すると500でCookieを削除しない", testLogoutUseCaseFails)
}

// currentuserが無いと401でUseCaseを呼ばない
func testLogoutWithoutCurrentUser(t *testing.T) {
	env := newSessionEnv(t, false)

	w := do(env.router, http.MethodDelete, unauthLogoutPath, "")

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401（%s）", w.Code, w.Body.String())
	}
	if got := errorMessages(t, w); !reflect.DeepEqual(got, []string{unauthenticatedMsg}) {
		t.Errorf("errors = %v, want [%s]", got, unauthenticatedMsg)
	}
	if env.accounts.updateCalls != 0 {
		t.Errorf("UpdateJTI() = %d回, want 0回（LogoutUseCaseを呼ばない）", env.accounts.updateCalls)
	}
	if c := accessTokenCookie(w); c != nil {
		t.Errorf("Cookie = %v, want 操作しない", c)
	}
}

// 認証済みで200
func testLogoutAuthenticated(t *testing.T) {
	env := newSessionEnv(t, false)

	w := do(env.router, http.MethodDelete, logoutPath, "")

	if w.Code != http.StatusOK || w.Body.String() != `{"message":"ログアウトしました。"}` {
		t.Errorf("status = %d, body = %q, want 200, {\"message\":\"ログアウトしました。\"}",
			w.Code, w.Body.String())
	}
	if env.accounts.updateCalls != 1 || env.accounts.updatedID != 7 {
		t.Errorf("UpdateJTI() = %d回 (id %d), want 1回 (id 7)",
			env.accounts.updateCalls, env.accounts.updatedID)
	}

	c := accessTokenCookie(w)
	if c == nil || c.Value != "" || c.MaxAge >= 0 || c.Path != "/" {
		t.Errorf("Cookie = %+v, want 値が空・Path /・MaxAge が負（削除）", c)
	}
}

// LogoutUseCaseが失敗すると500でCookieを削除しない
func testLogoutUseCaseFails(t *testing.T) {
	env := newSessionEnv(t, false)
	env.accounts.updateErr = errors.New("db down")

	w := do(env.router, http.MethodDelete, logoutPath, "")

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500（%s）", w.Code, w.Body.String())
	}
	if env.accounts.updateCalls != 1 {
		t.Errorf("UpdateJTI() = %d回, want 1回", env.accounts.updateCalls)
	}
	if c := accessTokenCookie(w); c != nil {
		t.Errorf("Cookie = %v, want 操作しない（ログアウトに失敗したのでCookieを消さない）", c)
	}
}
