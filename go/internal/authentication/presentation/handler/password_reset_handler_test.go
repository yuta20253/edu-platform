package handler_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/handler"
)

const (
	resetRequestPath = "/api/v1/password/reset/request"
	resetPath        = "/api/v1/password/reset"
	verifyPath       = "/api/v1/password/verify"

	resetRequestedBody = `{"message":"パスワード変更メールを送信しました。"}`
	missingResetBody   = `{"errors":["必須パラメータ「password_reset」がありません"]}`
	validChangeBody    = `{"password_reset":{"reset_password_token":"token",` +
		`"password":"newsecret123","password_confirmation":"newsecret123"}}`

	tokenBlankText        = "リセットトークンを入力してください"
	passwordBlankText     = "新しいパスワードを入力してください"
	confirmationBlankText = "新しいパスワード（確認）を入力してください"
	mismatchText          = "新しいパスワード（確認）と一致しません"
)

// handlerResetAccounts は、パスワードリセットの AccountRepository の偽物です。
type handlerResetAccounts struct {
	repository.AccountRepository

	account     *entity.Account
	notConsumed bool
	saveCalls   int
	findCalls   int
}

func (f *handlerResetAccounts) find() (*entity.Account, error) {
	f.findCalls++

	if f.account == nil {
		return nil, domainerrors.ErrAccountNotFound
	}

	return f.account, nil
}

func (f *handlerResetAccounts) FindByEmail(
	context.Context, valueobject.Email,
) (*entity.Account, error) {
	return f.find()
}

func (f *handlerResetAccounts) FindByResetToken(
	context.Context, string,
) (*entity.Account, error) {
	return f.find()
}

func (f *handlerResetAccounts) SaveResetToken(context.Context, uint, string, time.Time) error {
	f.saveCalls++

	return nil
}

func (f *handlerResetAccounts) UpdatePasswordAndConsumeResetToken(
	context.Context, uint, string, string, bool,
) (bool, error) {
	return !f.notConsumed, nil
}

type handlerAttributes struct {
	attrs repository.PasswordUpdateAttributes
}

func (f *handlerAttributes) FindPasswordUpdateAttributes(
	context.Context, uint,
) (repository.PasswordUpdateAttributes, error) {
	return f.attrs, nil
}

type handlerResetTokens struct{}

func (handlerResetTokens) Generate() (string, error) { return "token", nil }

type handlerDigester struct{}

func (handlerDigester) Digest(raw string) string { return "digest:" + raw }

type handlerResetNotifier struct{}

func (handlerResetNotifier) NotifyPasswordResetRequested(
	context.Context, usecase.PasswordResetMail,
) error {
	return nil
}

type resetEnv struct {
	router     *gin.Engine
	accounts   *handlerResetAccounts
	attributes *handlerAttributes
}

// newResetEnv は、有効なトークンを持つ、違反の無い教員を用意します。
func newResetEnv(t *testing.T) *resetEnv {
	t.Helper()

	account := newTeacherAccount(t)
	if err := account.IssuePasswordResetToken("digest:token", time.Now()); err != nil {
		t.Fatalf("IssuePasswordResetToken() error = %v", err)
	}

	period, err := valueobject.NewResetTokenValidityPeriod(6 * time.Hour)
	if err != nil {
		t.Fatalf("NewResetTokenValidityPeriod() error = %v", err)
	}

	role := "teacher"
	env := &resetEnv{
		accounts: &handlerResetAccounts{account: account},
		attributes: &handlerAttributes{attrs: repository.PasswordUpdateAttributes{
			Name: "山田太郎", NameKana: "ヤマダタロウ", RoleName: &role, HighSchoolExists: true,
		}},
	}
	lifecycle, digester := &service.PasswordResetLifecyclePolicy{}, handlerDigester{}
	roles := &fakeRoleRepo{names: map[uint]string{account.UserRoleID: role}}

	h := handler.NewPasswordResetHandler(
		usecase.NewRequestPasswordResetUseCase(
			env.accounts, handlerResetTokens{}, digester, fakeTransactionManager{},
			handlerResetNotifier{}, slog.New(slog.NewTextHandler(io.Discard, nil)),
		),
		usecase.NewChangePasswordUseCase(
			env.accounts, roles, lifecycle, digester, period, fakeHasher{}, fakeTransactionManager{},
			env.attributes, &service.PasswordUpdateValidationPolicy{},
		),
		usecase.NewVerifyResetTokenUseCase(env.accounts, lifecycle, digester, period),
	)

	env.router = newTestEngine()
	env.router.POST(resetRequestPath, h.RequestReset)
	env.router.PATCH(resetPath, h.ChangePassword)
	env.router.POST(verifyPath, h.VerifyResetToken)

	return env
}

// changeBody は、password_reset 配下に3項目を持つ本文を返します。
func changeBody(token, password, confirmation string) string {
	return `{"password_reset":{"reset_password_token":"` + token + `","password":"` + password +
		`","password_confirmation":"` + confirmation + `"}}`
}

// expireToken は、アカウントのトークンを期限切れにします。
func (e *resetEnv) expireToken() {
	e.accounts.account.ResetToken.IssuedAt = time.Now().Add(-7 * time.Hour)
}

func TestPasswordResetHandler(t *testing.T) {
	t.Run("依頼は200", testHandlerRequestReset)
	t.Run("依頼の入力", testHandlerRequestResetInput)
	t.Run("更新は200", testHandlerChangePassword)
	t.Run("キー欠落は400", testHandlerChangeMissingKey)
	t.Run("項目の欠落は422", testHandlerChangeBlankFields)
	t.Run("形式の不正は422", testHandlerChangeMalformed)
	t.Run("DomainErrorは422", testHandlerChangeDomainErrors)
	t.Run("属性の違反", testHandlerChangeAttributeViolations)
	t.Run("検証", testHandlerVerify)
	t.Run("検証の入力", testHandlerVerifyInput)
}

func testHandlerRequestReset(t *testing.T) {
	env := newResetEnv(t)

	w := do(env.router, http.MethodPost, resetRequestPath, `{"email":"taro@example.com"}`)

	requireStatus(t, w, http.StatusOK)

	if w.Body.String() != resetRequestedBody || env.accounts.saveCalls != 1 {
		t.Errorf("body = %s・保存 %d回", w.Body.String(), env.accounts.saveCalls)
	}

	env.accounts.account = nil
	unknown := do(env.router, http.MethodPost, resetRequestPath, `{"email":"none@example.com"}`)
	requireStatus(t, unknown, http.StatusOK)

	if unknown.Body.String() != resetRequestedBody {
		t.Errorf("body = %s, want 同じ文言", unknown.Body.String())
	}
}

func testHandlerRequestResetInput(t *testing.T) {
	bodies := []string{``, `{}`, `{"email":""}`, `{"email":"not-an-email"}`, `{"email":1}`, `[`}
	for _, body := range bodies {
		env := newResetEnv(t)

		w := do(env.router, http.MethodPost, resetRequestPath, body)

		if w.Code != http.StatusOK || w.Body.String() != resetRequestedBody ||
			env.accounts.findCalls != 0 {
			t.Errorf("%q: status=%d body=%s 検索 %d回", body, w.Code, w.Body.String(), env.accounts.findCalls)
		}
	}

	// binding:"email" なら拒否する形のアドレスも、UseCaseへ渡る
	env := newResetEnv(t)
	do(env.router, http.MethodPost, resetRequestPath, `{"email":"a@b"}`)

	if env.accounts.saveCalls != 1 {
		t.Errorf("a@b: 保存 %d回, want 1回", env.accounts.saveCalls)
	}
}

func testHandlerChangePassword(t *testing.T) {
	env := newResetEnv(t)

	w := do(env.router, http.MethodPatch, resetPath, validChangeBody)

	requireStatus(t, w, http.StatusOK)

	if w.Body.String() != `{"message":"パスワードを更新しました。"}` {
		t.Errorf("body = %s", w.Body.String())
	}
}

func testHandlerChangeMissingKey(t *testing.T) {
	bodies := []string{
		``, `{}`, `{"password_reset":null}`, `{"password":"x"}`, `[]`,
		// password_reset がオブジェクトでない本文は、無いものと同じ
		`{"password_reset":""}`, `{"password_reset":"x"}`, `{"password_reset":[]}`,
		`{"password_reset":[{"password":"x"}]}`, `{"password_reset":1}`, `{"password_reset":true}`,
	}
	for _, body := range bodies {
		env := newResetEnv(t)

		w := do(env.router, http.MethodPatch, resetPath, body)

		if w.Code != http.StatusBadRequest || w.Body.String() != missingResetBody {
			t.Errorf("%q: status=%d body=%s, want 400", body, w.Code, w.Body.String())
		}
	}
}

func testHandlerChangeBlankFields(t *testing.T) {
	allBlank := []string{tokenBlankText, passwordBlankText, confirmationBlankText}
	tests := []struct {
		name, body string
		want       []string
	}{
		{"全項目の欠落", `{"password_reset":{}}`, allBlank},
		{"全項目が空", changeBody("", "", ""), allBlank},
		{"全項目が空白だけ", changeBody(" ", "　", "　"), allBlank},
		{"確認の欠落は不一致にしない",
			`{"password_reset":{"reset_password_token":"token","password":"newsecret123"}}`,
			[]string{confirmationBlankText}},
		{"確認が空なら不一致も返す", changeBody("token", "newsecret123", ""),
			[]string{confirmationBlankText, mismatchText}},
		{"未入力と不一致をまとめて返す", changeBody("", "newsecret123", "other123"),
			[]string{tokenBlankText, mismatchText}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newResetEnv(t)

			w := do(env.router, http.MethodPatch, resetPath, tt.body)

			requireStatus(t, w, http.StatusUnprocessableEntity)

			if got := errorMessages(t, w); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("errors = %v, want %v", got, tt.want)
			}

			if env.accounts.findCalls != 0 {
				t.Errorf("検索 %d回, want 0回", env.accounts.findCalls)
			}
		})
	}
}

func testHandlerChangeMalformed(t *testing.T) {
	for _, body := range []string{`{"password_reset":`, `{"password_reset":{"password":1}}`} {
		env := newResetEnv(t)

		w := do(env.router, http.MethodPatch, resetPath, body)

		want := []string{"リクエストの形式が正しくありません"}
		if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
			t.Errorf("%q: status=%d body=%s", body, w.Code, w.Body.String())
		}
	}
}

type domainErrorCase struct {
	name    string
	setup   func(*resetEnv)
	body    string
	message string
}

func domainErrorCases() []domainErrorCase {
	long := strings.Repeat("a", 129)
	expired := "リセットトークンの有効期限が切れています"

	return []domainErrorCase{
		{"不一致トークン", func(e *resetEnv) { e.accounts.account = nil }, validChangeBody,
			"リセットトークンが不正です"},
		{"二重消費", func(e *resetEnv) { e.accounts.notConsumed = true }, validChangeBody,
			"リセットトークンが不正です"},
		{"期限切れ", (*resetEnv).expireToken, validChangeBody, expired},
		{"未発行", func(e *resetEnv) { e.accounts.account.ResetToken = nil }, validChangeBody, expired},
		{"確認の不一致", nil, changeBody("token", "newsecret123", "other123"), mismatchText},
		{"短すぎる", nil, changeBody("token", "abc", "abc"), "パスワードは6文字以上で入力してください"},
		{"長すぎる", nil, changeBody("token", long, long), "パスワードは128文字以内で入力してください"},
	}
}

func testHandlerChangeDomainErrors(t *testing.T) {
	for _, tt := range domainErrorCases() {
		t.Run(tt.name, func(t *testing.T) {
			env := newResetEnv(t)
			if tt.setup != nil {
				tt.setup(env)
			}

			w := do(env.router, http.MethodPatch, resetPath, tt.body)

			requireStatus(t, w, http.StatusUnprocessableEntity)

			if got := errorMessages(t, w); !reflect.DeepEqual(got, []string{tt.message}) {
				t.Errorf("errors = %v, want [%s]", got, tt.message)
			}
		})
	}
}

func testHandlerChangeAttributeViolations(t *testing.T) {
	env := newResetEnv(t)
	env.attributes.attrs.Name = ""
	env.attributes.attrs.HighSchoolExists = false

	w := do(env.router, http.MethodPatch, resetPath, validChangeBody)

	requireStatus(t, w, http.StatusUnprocessableEntity)

	want := []string{"名前を入力してください", "高校を入力してください"}
	if got := errorMessages(t, w); !reflect.DeepEqual(got, want) {
		t.Errorf("errors = %v, want %v", got, want)
	}
}

func testHandlerVerify(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(*resetEnv)
		status int
		body   string
	}{
		{"有効", nil, 200, `{"message":"トークンは有効です。"}`},
		{"不存在", func(e *resetEnv) { e.accounts.account = nil }, 404,
			`{"errors":["ユーザーが見つかりません。"]}`},
		{"期限切れ", (*resetEnv).expireToken, 401, `{"errors":["トークンの有効期限が切れています。"]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newResetEnv(t)
			if tt.setup != nil {
				tt.setup(env)
			}

			w := do(env.router, http.MethodPost, verifyPath, `{"reset_password_token":"token"}`)

			if w.Code != tt.status || w.Body.String() != tt.body {
				t.Errorf("status=%d body=%s, want %d %s", w.Code, w.Body.String(), tt.status, tt.body)
			}
		})
	}
}

// トークンの欠落・空・空白だけは、UseCaseで該当なしになる
func testHandlerVerifyInput(t *testing.T) {
	bodies := []string{``, `{}`, `{"reset_password_token":""}`, `{"reset_password_token":" "}`, `[`}
	for _, body := range bodies {
		env := newResetEnv(t)
		env.accounts.account = nil

		w := do(env.router, http.MethodPost, verifyPath, body)

		if w.Code != http.StatusNotFound || env.accounts.findCalls != 1 {
			t.Errorf("%q: status=%d 検索 %d回, want 404・1回", body, w.Code, env.accounts.findCalls)
		}
	}
}
