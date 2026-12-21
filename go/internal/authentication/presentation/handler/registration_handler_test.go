package handler_test

import (
	"context"
	"encoding/json"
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
)

const (
	studentSignUpPath = "/api/v1/student/signup"
	teacherSignUpPath = "/api/v1/teacher/signup"
	adminSignUpPath   = "/api/v1/admin/signup"

	signUpSchoolID  = uint(10)
	signUpGradeID   = uint(20)
	signUpNewEmail  = "new@example.com"
	signUpPassword  = "secret123"
	signUpUserKey   = "user"
	missingUserText = "必須パラメータ「user」がありません"
)

// signUpAccounts は、登録に使う AccountRepository の偽物です。
// 生徒コード ABC-001 に、学校10の仮アカウント（元のメールアドレス taro@example.com）を持ちます。
type signUpAccounts struct {
	createErr    error
	provisional  *entity.Account
	createCalls  int
	createParams repository.CreateAccountParams
	activateID   uint
}

func (f *signUpAccounts) FindByStudentNumber(context.Context, string) (*entity.Account, error) {
	if f.provisional == nil {
		return nil, domainerrors.ErrAccountNotFound
	}

	return f.provisional, nil
}

func (f *signUpAccounts) Create(
	_ context.Context, params repository.CreateAccountParams,
) (*entity.Account, error) {
	f.createCalls++
	f.createParams = params

	if f.createErr != nil {
		return nil, f.createErr
	}

	return entity.NewAccount(entity.NewAccountInput{
		ID: 100, Email: params.Email, PasswordHash: params.PasswordHash,
		UserRoleID: params.UserRoleID, JTI: "jti-new",
		HighSchoolID: params.HighSchoolID, GradeID: params.GradeID,
	})
}

func (f *signUpAccounts) ActivateProvisionalAccount(
	_ context.Context, id uint, _ repository.ActivateAccountParams,
) error {
	f.activateID = id

	return nil
}

func (*signUpAccounts) FindByID(context.Context, uint) (*entity.Account, error) { return nil, nil }

func (*signUpAccounts) FindByEmail(context.Context, valueobject.Email) (*entity.Account, error) {
	return nil, nil
}

func (*signUpAccounts) FindByResetToken(context.Context, string) (*entity.Account, error) {
	return nil, nil
}

func (*signUpAccounts) UpdateJTI(context.Context, uint, string) error { return nil }

func (*signUpAccounts) SaveResetToken(context.Context, uint, string, time.Time) error { return nil }

func (*signUpAccounts) UpdatePasswordAndConsumeResetToken(
	context.Context, uint, string, string, bool,
) (bool, error) {
	return false, nil
}

// signUpRoles は、student=1・teacher=2・admin=3 の UserRoleRepository の偽物です。
type signUpRoles struct{}

func (signUpRoles) FindByName(_ context.Context, name string) (uint, bool, error) {
	ids := map[string]uint{
		valueobject.RoleNameStudent: 1, valueobject.RoleNameTeacher: 2, valueobject.RoleNameAdmin: 3,
	}
	id, found := ids[name]

	return id, found, nil
}

func (signUpRoles) FindByID(context.Context, uint) (string, bool, error) { return "", false, nil }

// signUpHighSchools は、学校10（学校コード ABC・生徒コードで管理されない）だけを持つ偽物です。
type signUpHighSchools struct{}

func (signUpHighSchools) ExistsHighSchool(_ context.Context, id uint) (bool, error) {
	return id == signUpSchoolID, nil
}

func (signUpHighSchools) FindHighSchoolByID(
	_ context.Context, id uint,
) (application.HighSchoolSummary, bool, error) {
	if id != signUpSchoolID {
		return application.HighSchoolSummary{}, false, nil
	}

	return application.HighSchoolSummary{ID: id, Name: "第一高校", SchoolCode: "ABC"}, true, nil
}

// signUpGrades は、学校10に属する学年20だけを持つ偽物です。
type signUpGrades struct{}

func (signUpGrades) ExistsGradeInHighSchool(
	_ context.Context, highSchoolID, gradeID uint,
) (bool, error) {
	return highSchoolID == signUpSchoolID && gradeID == signUpGradeID, nil
}

func (signUpGrades) FindGradeByID(context.Context, uint) (application.GradeSummary, bool, error) {
	return application.GradeSummary{}, false, nil
}

type signUpNotifier struct{ calls int }

func (f *signUpNotifier) NotifyAccountActivated(
	_ context.Context, _ usecase.AccountActivationMail,
) error {
	f.calls++

	return nil
}

type signUpEnv struct {
	router   *gin.Engine
	accounts *signUpAccounts
	notifier *signUpNotifier
}

// newSignUpEnv は、3つのパスに同じ RegistrationHandler.SignUp を登録したルーターを用意します。
func newSignUpEnv(t *testing.T) *signUpEnv {
	t.Helper()

	provisional, err := entity.NewAccount(entity.NewAccountInput{
		ID: 7, Email: mustEmail(t, "taro@example.com"), PasswordHash: "hash", UserRoleID: 1, JTI: "jti-7",
		HighSchoolID: ptrTo(signUpSchoolID), PasswordResetRequired: true,
	})
	if err != nil {
		t.Fatalf("NewAccount() error = %v", err)
	}

	env := &signUpEnv{
		accounts: &signUpAccounts{provisional: provisional}, notifier: &signUpNotifier{},
	}
	register := usecase.NewRegisterUseCase(
		signUpRoles{}, signUpHighSchools{}, signUpGrades{}, env.accounts,
		&service.RegistrationEligibilityPolicy{}, &service.ProvisionalAccountActivationPolicy{},
		fakeHasher{}, fakeTransactionManager{}, newAssembler(), env.notifier,
	)
	h := handler.NewRegistrationHandler(register)

	env.router = newTestEngine()
	for _, path := range []string{studentSignUpPath, teacherSignUpPath, adminSignUpPath} {
		env.router.POST(path, h.SignUp)
	}

	return env
}

func mustEmail(t *testing.T, raw string) valueobject.Email {
	t.Helper()

	email, err := valueobject.NewEmail(raw)
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}

	return email
}

func ptrTo[T any](v T) *T { return &v }

// signUpBody は、user 配下に fields を持つ本文を返します。
func signUpBody(t *testing.T, fields map[string]any) string {
	t.Helper()

	body, err := json.Marshal(map[string]any{signUpUserKey: fields})
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	return string(body)
}

// teacherFields は、教員として登録する user の項目です。
func teacherFields() map[string]any {
	return map[string]any{
		"email": signUpNewEmail, "password": signUpPassword, "password_confirmation": signUpPassword,
		"name": "山田太郎", "name_kana": "ヤマダタロウ", "user_role_name": "teacher",
		"high_school_id": signUpSchoolID, "grade_id": signUpGradeID,
	}
}

// without は、fields から keys を除いた複製を返します。
func without(fields map[string]any, keys ...string) map[string]any {
	out := map[string]any{}
	for k, v := range fields {
		out[k] = v
	}

	for _, k := range keys {
		delete(out, k)
	}

	return out
}

// with は、fields に key を設定した複製を返します。
func with(fields map[string]any, key string, value any) map[string]any {
	out := without(fields)
	out[key] = value

	return out
}

func TestRegistrationHandler_SignUp(t *testing.T) {
	t.Run("正常系で201を返す", testSignUpCreated)
	t.Run("user_role_nameがRoleNameに渡る", testSignUpRoleNamePassed)
	t.Run("3つのパスで同じ結果になる", testSignUpSamePaths)
	t.Run("本文が最上位のキーで包まれない", testSignUpBodyNotWrapped)
	t.Run("生徒コードで仮アカウントを有効化して201を返す", testSignUpActivation)
	t.Run("userキーが無いと400", testSignUpMissingUser)
	t.Run("メールアドレスの形式不正で422", testSignUpInvalidEmail)
	t.Run("氏名カナがカタカナでないと422", testSignUpNameKanaNotKatakana)
	t.Run("生徒コードの形式不正で422", testSignUpInvalidStudentNumber)
	t.Run("生徒以外が形式不正の生徒コードを送っても無視して通常登録になる", testSignUpNonStudentMalformedNumber)
	t.Run("空白だけの生徒コードは形式不正にならず通常登録になる", testSignUpBlankStudentNumber)
	t.Run("パスワード未入力で422", testSignUpPasswordBlank)
	t.Run("氏名・氏名カナは100文字までで超えると422", testSignUpNameLength)
	t.Run("メールアドレスは255文字までで超えると422", testSignUpEmailLength)
	t.Run("有効化でも文字数の上限を超えると422", testSignUpActivationLength)
	t.Run("必須項目が未入力だとすべて422で返す", testSignUpRequiredFields)
	t.Run("氏名・氏名カナが未入力でもUseCaseへ渡る", testSignUpNamesOptional)
	t.Run("JSONとして読めない本文で422", testSignUpMalformedBody)
	t.Run("UseCaseのDomain Errorが422で返る", testSignUpDomainError)
	t.Run("UseCaseの想定外のエラーが500で返る", testSignUpUnexpectedError)
}

// 正常系で201を返す
func testSignUpCreated(t *testing.T) {
	env := newSignUpEnv(t)

	w := do(env.router, http.MethodPost, teacherSignUpPath, signUpBody(t, teacherFields()))

	requireStatus(t, w, http.StatusCreated)

	got := decode(t, w)
	if got["id"] != float64(100) || got["email"] != signUpNewEmail {
		t.Errorf("body id=%v email=%v, want 100・%s", got["id"], got["email"], signUpNewEmail)
	}

	if env.accounts.createCalls != 1 {
		t.Errorf("Create %d回, want 1回", env.accounts.createCalls)
	}
}

// user_role_nameがRoleNameに渡る
func testSignUpRoleNamePassed(t *testing.T) {
	env := newSignUpEnv(t)

	w := do(env.router, http.MethodPost, teacherSignUpPath, signUpBody(t, teacherFields()))

	requireStatus(t, w, http.StatusCreated)

	role, _ := decode(t, w)["user_role"].(map[string]any)
	if role["name"] != "teacher" || env.accounts.createParams.UserRoleID != 2 {
		t.Errorf("user_role = %v・ロールID %d, want teacher・2", role, env.accounts.createParams.UserRoleID)
	}
}

// 3つのパスで同じ結果になる
func testSignUpSamePaths(t *testing.T) {
	for _, path := range []string{studentSignUpPath, teacherSignUpPath, adminSignUpPath} {
		env := newSignUpEnv(t)

		w := do(env.router, http.MethodPost, path, signUpBody(t, teacherFields()))

		role, _ := decode(t, w)["user_role"].(map[string]any)
		if w.Code != http.StatusCreated || role["name"] != "teacher" {
			t.Errorf("%s: status=%d user_role=%v, want 201・teacher（パスに依存しない）", path, w.Code, role)
		}
	}
}

// 本文が最上位のキーで包まれない
func testSignUpBodyNotWrapped(t *testing.T) {
	env := newSignUpEnv(t)

	w := do(env.router, http.MethodPost, teacherSignUpPath, signUpBody(t, teacherFields()))

	got := decode(t, w)
	if _, wrapped := got["user"]; wrapped {
		t.Errorf("body = %v, want user キーで包まれない", got)
	}

	keys := []string{"id", "name", "name_kana", "email", "user_role", "high_school", "grade"}
	for _, key := range keys {
		if _, ok := got[key]; !ok {
			t.Errorf("body に %q が無い: %v", key, got)
		}
	}
}

// 生徒コードで仮アカウントを有効化して201を返す
func testSignUpActivation(t *testing.T) {
	env := newSignUpEnv(t)
	fields := without(teacherFields(), "grade_id")
	fields["user_role_name"] = "student"
	fields["student_number"] = "ABC-001"

	w := do(env.router, http.MethodPost, studentSignUpPath, signUpBody(t, fields))

	requireStatus(t, w, http.StatusCreated)

	got := decode(t, w)
	if got["id"] != float64(7) || got["email"] != signUpNewEmail ||
		env.accounts.activateID != 7 || env.notifier.calls != 1 || env.accounts.createCalls != 0 {
		t.Errorf("id=%v email=%v・Activate ID %d・通知 %d回・Create %d回, want 有効化したアカウント7",
			got["id"], got["email"], env.accounts.activateID, env.notifier.calls, env.accounts.createCalls)
	}
}

// userキーが無いと400
func testSignUpMissingUser(t *testing.T) {
	for _, body := range []string{`{}`, `{"user":null}`, ``, `{"email":"a@example.com"}`} {
		env := newSignUpEnv(t)

		w := do(env.router, http.MethodPost, teacherSignUpPath, body)

		if w.Code != http.StatusBadRequest ||
			w.Body.String() != `{"errors":["`+missingUserText+`"]}` {
			t.Errorf("body %q: status=%d %s, want 400・user が無い旨", body, w.Code, w.Body.String())
		}

		if env.accounts.createCalls != 0 {
			t.Errorf("body %q: Create %d回, want 0回", body, env.accounts.createCalls)
		}
	}
}

// メールアドレスの形式不正で422
func testSignUpInvalidEmail(t *testing.T) {
	env := newSignUpEnv(t)

	w := do(env.router, http.MethodPost, teacherSignUpPath,
		signUpBody(t, with(teacherFields(), "email", "not-an-email")))

	requireStatus(t, w, http.StatusUnprocessableEntity)

	if got := errorMessages(t, w); !reflect.DeepEqual(got, []string{"メールアドレスの形式が正しくありません"}) {
		t.Errorf("errors = %v, want メールアドレスの形式不正", got)
	}

	// a@b のように、ドメインにドットが無いメールアドレスも通る（Deviseと同じ規則）
	shortDomain := signUpBody(t, with(teacherFields(), "email", "a@b"))
	ok := do(env.router, http.MethodPost, teacherSignUpPath, shortDomain)
	requireStatus(t, ok, http.StatusCreated)
}

// 氏名カナがカタカナでないと422
func testSignUpNameKanaNotKatakana(t *testing.T) {
	for _, kana := range []string{"やまだたろう", "Yamada", "山田"} {
		env := newSignUpEnv(t)

		w := do(env.router, http.MethodPost, teacherSignUpPath,
			signUpBody(t, with(teacherFields(), "name_kana", kana)))

		want := []string{"氏名カナはカタカナで入力してください"}
		if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
			t.Errorf("name_kana %q: status=%d errors=%v, want 422・%v",
				kana, w.Code, errorMessages(t, w), want)
		}
	}

	for _, kana := range []string{"ヤマダ タロウ", "ヤマダ　タロウ", "ヤマダ・タロウ", "ヤマダー", "ﾔﾏﾀ"} {
		env := newSignUpEnv(t)

		w := do(env.router, http.MethodPost, teacherSignUpPath,
			signUpBody(t, with(teacherFields(), "name_kana", kana)))

		if w.Code != http.StatusCreated {
			t.Errorf("name_kana %q: status=%d, want 201", kana, w.Code)
		}
	}
}

// 生徒コードの形式不正で422
func testSignUpInvalidStudentNumber(t *testing.T) {
	for _, number := range []string{"abc", "ABC001", "ABC-", "-001", "ABC-001-002", "abc-001"} {
		env := newSignUpEnv(t)
		fields := with(without(teacherFields(), "grade_id"), "user_role_name", "student")
		fields["student_number"] = number

		w := do(env.router, http.MethodPost, studentSignUpPath, signUpBody(t, fields))

		want := []string{"生徒コードの形式が正しくありません"}
		if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
			t.Errorf("student_number %q: status=%d errors=%v, want 422・%v",
				number, w.Code, errorMessages(t, w), want)
		}
	}
}

// 生徒以外が形式不正の生徒コードを送っても無視して通常登録になる（Rails現行は生徒のみ検証する）
func testSignUpNonStudentMalformedNumber(t *testing.T) {
	env := newSignUpEnv(t)
	fields := teacherFields()
	fields["student_number"] = "abc"

	w := do(env.router, http.MethodPost, studentSignUpPath, signUpBody(t, fields))

	if w.Code != http.StatusCreated || env.accounts.createCalls != 1 {
		t.Errorf("status=%d Create %d回, want 201・通常登録", w.Code, env.accounts.createCalls)
	}
}

// 空白だけの生徒コードは形式不正にならず通常登録になる
func testSignUpBlankStudentNumber(t *testing.T) {
	for _, blank := range []string{"", " ", "　"} {
		env := newSignUpEnv(t)
		fields := with(teacherFields(), "user_role_name", "student")
		fields["student_number"] = blank

		w := do(env.router, http.MethodPost, studentSignUpPath, signUpBody(t, fields))

		if w.Code != http.StatusCreated || env.accounts.createCalls != 1 || env.notifier.calls != 0 {
			t.Errorf("student_number %q: status=%d Create %d回 通知 %d回, want 201・通常登録",
				blank, w.Code, env.accounts.createCalls, env.notifier.calls)
		}
	}
}

// lengthCase は、項目の文字数の境界の入力と、期待する結果です。
type lengthCase struct {
	name    string
	field   string
	value   string
	wantMsg string
}

func lengthCases() []lengthCase {
	return []lengthCase{
		{"氏名100文字", "name", strings.Repeat("あ", 100), ""},
		{"氏名101文字", "name", strings.Repeat("あ", 101), "氏名は100文字以内で入力してください"},
		{"氏名カナ100文字", "name_kana", strings.Repeat("ア", 100), ""},
		{
			"氏名カナ101文字", "name_kana", strings.Repeat("ア", 101),
			"氏名カナは100文字以内で入力してください",
		},
		{"メールアドレス255文字", "email", strings.Repeat("a", 243) + "@example.com", ""},
		{
			"メールアドレス256文字", "email", strings.Repeat("a", 244) + "@example.com",
			"メールアドレスは255文字以内で入力してください",
		},
	}
}

// requireLength は、入力の文字数に応じて、201（上限以内）か422（上限超過）になることを確かめます。
func requireLength(t *testing.T, tc lengthCase, w *httptest.ResponseRecorder, wantStatus int) {
	t.Helper()

	if w.Code != wantStatus {
		t.Errorf("%s: status = %d, want %d（%s）", tc.name, w.Code, wantStatus, w.Body.String())

		return
	}

	if tc.wantMsg != "" && !reflect.DeepEqual(errorMessages(t, w), []string{tc.wantMsg}) {
		t.Errorf("%s: errors = %v, want [%s]", tc.name, errorMessages(t, w), tc.wantMsg)
	}
}

// 氏名・氏名カナは100文字までで超えると422
func testSignUpNameLength(t *testing.T) {
	for _, tc := range lengthCases() {
		if tc.field == "email" {
			continue
		}

		env := newSignUpEnv(t)

		w := do(env.router, http.MethodPost, teacherSignUpPath,
			signUpBody(t, with(teacherFields(), tc.field, tc.value)))

		want := http.StatusCreated
		if tc.wantMsg != "" {
			want = http.StatusUnprocessableEntity
		}

		requireLength(t, tc, w, want)

		if tc.wantMsg != "" && env.accounts.createCalls != 0 {
			t.Errorf("%s: Create %d回, want 0回", tc.name, env.accounts.createCalls)
		}
	}
}

// メールアドレスは255文字までで超えると422
func testSignUpEmailLength(t *testing.T) {
	for _, tc := range lengthCases() {
		if tc.field != "email" {
			continue
		}

		env := newSignUpEnv(t)

		w := do(env.router, http.MethodPost, teacherSignUpPath,
			signUpBody(t, with(teacherFields(), tc.field, tc.value)))

		want := http.StatusCreated
		if tc.wantMsg != "" {
			want = http.StatusUnprocessableEntity
		}

		requireLength(t, tc, w, want)
	}
}

// 有効化でも文字数の上限を超えると422
func testSignUpActivationLength(t *testing.T) {
	for _, tc := range lengthCases() {
		if tc.wantMsg == "" {
			continue
		}

		env := newSignUpEnv(t)
		fields := with(without(teacherFields(), "grade_id"), "user_role_name", "student")
		fields["student_number"] = "ABC-001"
		fields[tc.field] = tc.value

		w := do(env.router, http.MethodPost, studentSignUpPath, signUpBody(t, fields))

		requireLength(t, tc, w, http.StatusUnprocessableEntity)

		if env.accounts.activateID != 0 || env.notifier.calls != 0 {
			t.Errorf("%s: Activate ID %d・通知 %d回, want 0・0回", tc.name,
				env.accounts.activateID, env.notifier.calls)
		}
	}
}

// パスワード未入力で422
func testSignUpPasswordBlank(t *testing.T) {
	env := newSignUpEnv(t)

	w := do(env.router, http.MethodPost, teacherSignUpPath,
		signUpBody(t, without(teacherFields(), "password")))

	requireStatus(t, w, http.StatusUnprocessableEntity)

	if got := errorMessages(t, w); !reflect.DeepEqual(got, []string{"パスワードを入力してください"}) {
		t.Errorf("errors = %v, want パスワード未入力", got)
	}
}

// 必須項目が未入力だとすべて422で返す
func testSignUpRequiredFields(t *testing.T) {
	env := newSignUpEnv(t)

	w := do(env.router, http.MethodPost, teacherSignUpPath, signUpBody(t, map[string]any{}))

	requireStatus(t, w, http.StatusUnprocessableEntity)

	want := []string{
		"メールアドレスを入力してください", "パスワードを入力してください",
		"パスワード（確認）を入力してください", "ロールを入力してください",
	}
	if got := errorMessages(t, w); !reflect.DeepEqual(got, want) {
		t.Errorf("errors = %v, want %v", got, want)
	}

	if env.accounts.createCalls != 0 {
		t.Errorf("Create %d回, want 0回", env.accounts.createCalls)
	}
}

// 氏名・氏名カナが未入力でもUseCaseへ渡る
func testSignUpNamesOptional(t *testing.T) {
	env := newSignUpEnv(t)
	fields := without(teacherFields(), "name", "name_kana", "high_school_id", "grade_id")
	fields["user_role_name"] = "admin"

	w := do(env.router, http.MethodPost, adminSignUpPath, signUpBody(t, fields))

	requireStatus(t, w, http.StatusCreated)

	params := env.accounts.createParams
	if env.accounts.createCalls != 1 || params.Name != "" || params.NameKana != "" ||
		params.HighSchoolID != nil || params.GradeID != nil {
		t.Errorf("Create %d回・params=%+v, want 氏名・高校・学年が空で1回", env.accounts.createCalls, params)
	}
}

// JSONとして読めない本文で422
func testSignUpMalformedBody(t *testing.T) {
	for _, body := range []string{`{"user":`, `{"user":{"high_school_id":"abc"}}`} {
		env := newSignUpEnv(t)

		w := do(env.router, http.MethodPost, teacherSignUpPath, body)

		want := []string{"リクエストの形式が正しくありません"}
		if w.Code != http.StatusUnprocessableEntity || !reflect.DeepEqual(errorMessages(t, w), want) {
			t.Errorf("body %q: status=%d errors=%v, want 422・%v", body, w.Code, errorMessages(t, w), want)
		}
	}
}

// UseCaseのDomain Errorが422で返る
func testSignUpDomainError(t *testing.T) {
	env := newSignUpEnv(t)
	env.accounts.createErr = domainerrors.ErrEmailAlreadyTaken

	w := do(env.router, http.MethodPost, teacherSignUpPath, signUpBody(t, teacherFields()))

	requireStatus(t, w, http.StatusUnprocessableEntity)

	want := []string{domainerrors.ErrEmailAlreadyTaken.Error()}
	if got := errorMessages(t, w); !reflect.DeepEqual(got, want) {
		t.Errorf("errors = %v, want %v", got, want)
	}
}

// UseCaseの想定外のエラーが500で返る
func testSignUpUnexpectedError(t *testing.T) {
	env := newSignUpEnv(t)
	env.accounts.createErr = context.DeadlineExceeded

	w := do(env.router, http.MethodPost, teacherSignUpPath, signUpBody(t, teacherFields()))

	requireStatus(t, w, http.StatusInternalServerError)
}
