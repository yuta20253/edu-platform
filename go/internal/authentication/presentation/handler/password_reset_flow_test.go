package handler_test

import (
	"context"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/mail"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const resetLinkPrefix = "http://localhost:3000/password/reset/"

// bodySender は、送ったメールの本文をチャネルで知らせる mail.Sender の偽物です。
type bodySender chan string

func (s bodySender) Send(_ context.Context, _, _, body string) error {
	s <- body

	return nil
}

// resetFlow は、実際のRepository・ダイジェスト・通知でつないだ、パスワードリセットの部品です。
type resetFlow struct {
	registrationFlowEnv
	sent   bodySender
	issuer *usecase.IssuePasswordSetupTokenUseCase
}

// newResetFlow は、登録・ログインのルーターに、パスワードリセットの3つのルートを追加します。
func newResetFlow(t *testing.T) *resetFlow {
	t.Helper()

	flow := &resetFlow{registrationFlowEnv: *newRegistrationFlowEnv(t), sent: make(bodySender, 1)}
	db := flow.tx

	digester, err := security.NewDeviseResetTokenDigester(registrationFlowSecretKey)
	if err != nil {
		t.Fatalf("NewDeviseResetTokenDigester() error = %v", err)
	}

	period, err := valueobject.NewResetTokenValidityPeriod(6 * time.Hour)
	if err != nil {
		t.Fatalf("NewResetTokenValidityPeriod() error = %v", err)
	}

	accounts := gormrepo.NewAccountRepository(db)
	transactions := gormtx.NewTransactionManager(db)
	tokens := security.NewSecureTokenGenerator()
	lifecycle := &service.PasswordResetLifecyclePolicy{}
	logger := slog.New(slog.DiscardHandler)
	notifier := mail.NewAuthNotifier("http://localhost:3000", flow.sent, logger)

	h := handler.NewPasswordResetHandler(
		usecase.NewRequestPasswordResetUseCase(
			accounts, tokens, digester, transactions, notifier, logger,
		),
		usecase.NewChangePasswordUseCase(
			accounts, gormrepo.NewUserRoleRepository(db), lifecycle, digester, period,
			security.NewBcryptPasswordHasher(), transactions,
			gormrepo.NewPasswordUpdateAttributesRepository(db), &service.PasswordUpdateValidationPolicy{},
		),
		usecase.NewVerifyResetTokenUseCase(accounts, lifecycle, digester, period),
	)
	flow.router.POST(resetRequestPath, h.RequestReset)
	flow.router.PATCH(resetPath, h.ChangePassword)
	flow.router.POST(verifyPath, h.VerifyResetToken)

	flow.issuer = usecase.NewIssuePasswordSetupTokenUseCase(accounts, tokens, digester, transactions)

	return flow
}

// requestToken は、再設定を依頼し、送られたメールのリンクからトークンを取り出します。
func (f *resetFlow) requestToken(t *testing.T, email string) string {
	t.Helper()

	w := do(f.router, http.MethodPost, resetRequestPath, `{"email":"`+email+`"}`)
	requireStatus(t, w, http.StatusOK)

	select {
	case body := <-f.sent:
		_, token, found := strings.Cut(body, resetLinkPrefix)
		if !found || token == "" {
			t.Fatalf("本文にリンクが無い: %s", body)
		}

		return token
	case <-time.After(5 * time.Second):
		t.Fatal("メールが送られませんでした")

		return ""
	}
}

func (f *resetFlow) change(token, password string) (int, string) {
	w := do(f.router, http.MethodPatch, resetPath, changeBody(token, password, password))

	return w.Code, w.Body.String()
}

func (f *resetFlow) verify(token string) int {
	body := `{"reset_password_token":"` + token + `"}`

	return do(f.router, http.MethodPost, verifyPath, body).Code
}

// insertResetUser は、氏名と所属の揃った利用者を作ります。values で列を上書きします。
func (f *resetFlow) insertResetUser(t *testing.T, values map[string]any) (uint, string) {
	t.Helper()

	suffix := testdb.Unique(t)
	email := "reset" + suffix + "@example.com"
	row := map[string]any{
		"email": email, "encrypted_password": "old-hash", "jti": "jti-" + suffix,
		"name": "山田太郎", "name_kana": "ヤマダタロウ", "user_role_id": flowRoleID(t, f.tx, studentRoleName),
		"high_school_id": f.highSchoolID, "grade_id": f.gradeID,
	}
	for column, value := range values {
		row[column] = value
	}

	return testdb.Insert(t, f.tx, testdb.Users, row), email
}

// userRow は、パスワード更新・有効化で変わる列です。
type userRow struct {
	Email             string
	EncryptedPassword string
	Activated         bool
}

func reloadUser(t *testing.T, tx *gorm.DB, id uint) userRow {
	t.Helper()

	var row userRow

	err := tx.Raw("SELECT email, encrypted_password, activated_at IS NOT NULL AS activated"+
		" FROM users WHERE id = ?", id).Scan(&row).Error
	if err != nil {
		t.Fatalf("ユーザーの取得に失敗しました: %v", err)
	}

	return row
}

func TestPasswordResetFlow(t *testing.T) {
	t.Run("依頼から更新してログインできる", testResetFlowCompletes)
	t.Run("ロールが無い利用者はパスワードを更新できない", testResetFlowRoleless)
	t.Run("ロールが無い仮アカウントは有効化できない", testResetFlowRolelessActivation)
}

func testResetFlowCompletes(t *testing.T) {
	f := newResetFlow(t)
	id, email := f.insertResetUser(t, map[string]any{"password_reset_required": true})

	token := f.requestToken(t, email)

	if status := f.verify(token); status != http.StatusOK {
		t.Errorf("verify status = %d, want 200", status)
	}

	if status, body := f.change(token, registrationFlowPassword); status != http.StatusOK {
		t.Fatalf("PATCH status = %d, body = %s", status, body)
	}

	if status := f.login(email, registrationFlowPassword); status != http.StatusOK {
		t.Errorf("ログイン status = %d, want 200", status)
	}

	var required bool
	if err := f.tx.Raw("SELECT password_reset_required FROM users WHERE id = ?", id).
		Scan(&required).Error; err != nil || required {
		t.Errorf("password_reset_required = %v, %v, want false", required, err)
	}

	// 同じトークンは2回使えない
	if status, _ := f.change(token, "another123"); status != http.StatusUnprocessableEntity {
		t.Errorf("2回目の PATCH status = %d, want 422", status)
	}
}

func testResetFlowRoleless(t *testing.T) {
	f := newResetFlow(t)
	number := "X-" + strings.ToUpper(testdb.Unique(t))
	tests := []struct {
		name   string
		values map[string]any
		body   string
	}{
		{"生徒コードなし", map[string]any{"user_role_id": nil},
			`{"errors":["ロールを入力してください"]`},
		{"生徒コードあり", map[string]any{"user_role_id": nil, "student_number": number},
			`{"errors":["生徒コードは入力しないでください","ロールを入力してください"]`},
	}

	for _, tt := range tests {
		id, email := f.insertResetUser(t, tt.values)

		status, body := f.change(f.requestToken(t, email), registrationFlowPassword)

		if status != http.StatusUnprocessableEntity || !strings.HasPrefix(body, tt.body) {
			t.Errorf("%s: status=%d body=%s, want 422 %s", tt.name, status, body, tt.body)
		}

		if row := reloadUser(t, f.tx, id); row.EncryptedPassword != "old-hash" {
			t.Errorf("%s: パスワードが変わった", tt.name)
		}
	}
}

func testResetFlowRolelessActivation(t *testing.T) {
	f := newResetFlow(t)
	err := f.tx.Exec("UPDATE users SET user_role_id = NULL WHERE id = ?", f.provisional).Error
	if err != nil {
		t.Fatalf("ロールの削除に失敗しました: %v", err)
	}
	before := reloadUser(t, f.tx, f.provisional)

	w := do(f.router, http.MethodPost, studentSignUpPath, signUpBody(t, f.activationFields(t)))

	requireStatus(t, w, http.StatusUnprocessableEntity)

	want := []string{"生徒コードは入力しないでください", "ロールを入力してください"}
	if got := errorMessages(t, w); !reflect.DeepEqual(got, want) {
		t.Errorf("errors = %v, want %v", got, want)
	}

	if after := reloadUser(t, f.tx, f.provisional); after != before {
		t.Errorf("row = %+v, want 変更前 %+v のまま", after, before)
	}
}

// activationFields は、仮アカウントを有効化する user の項目です。
func (f *resetFlow) activationFields(t *testing.T) map[string]any {
	t.Helper()

	return map[string]any{
		"email": "activated" + testdb.Unique(t) + "@example.com", "password": registrationFlowPassword,
		"password_confirmation": registrationFlowPassword, "name": "山田太郎", "name_kana": "ヤマダタロウ",
		"user_role_name": "student", "high_school_id": f.highSchoolID,
		"student_number": f.studentNumber(),
	}
}

// 招待で発行したトークンは、仮アカウントの有効化で使えなくなる
func TestStaleInvitationToken(t *testing.T) {
	f := newResetFlow(t)

	issued, err := f.issuer.Execute(
		context.Background(), dto.IssuePasswordSetupTokenCommand{AccountID: f.provisional},
	)
	if err != nil {
		t.Fatalf("IssuePasswordSetupToken error = %v", err)
	}

	if status := f.verify(issued.RawToken); status != http.StatusOK {
		t.Fatalf("有効化前の verify status = %d, want 200", status)
	}

	w := do(f.router, http.MethodPost, studentSignUpPath, signUpBody(t, f.activationFields(t)))
	requireStatus(t, w, http.StatusCreated)

	status, body := f.change(issued.RawToken, "another123")
	if status != http.StatusUnprocessableEntity {
		t.Errorf("PATCH status = %d, body = %s, want 422", status, body)
	}

	if status := f.verify(issued.RawToken); status != http.StatusNotFound {
		t.Errorf("verify status = %d, want 404", status)
	}
}
