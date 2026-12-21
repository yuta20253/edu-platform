package handler_test

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/gormrepo"
	"github.com/yuta20253/edu-platform/go/internal/authentication/infrastructure/security"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const (
	registrationFlowSecretKey = "registration-flow-test-secret-key"
	registrationFlowPassword  = "newsecret123"
	studentRoleName           = 1
	teacherRoleName           = 2
)

// flowNotifier は、有効化完了メールの内容を記録する AccountActivationNotifier の偽物です。
type flowNotifier struct {
	mails []usecase.AccountActivationMail
}

func (f *flowNotifier) NotifyAccountActivated(
	_ context.Context, mail usecase.AccountActivationMail,
) error {
	f.mails = append(f.mails, mail)

	return nil
}

// registrationFlowEnv は、実際のRepository・master-data（テスト用DB）・パスワードのハッシュ化でつないだ、
// 登録・ログインのルーターと、そこに用意した高校・学年・仮アカウントです。
// プロフィール・教員の権限設定・有効化完了メールの送信だけ偽物です。
type registrationFlowEnv struct {
	router       *gin.Engine
	tx           *gorm.DB
	notifier     *flowNotifier
	highSchoolID uint
	gradeID      uint
	schoolCode   string
	provisional  uint
	oldEmail     string
}

// newRegistrationFlowEnv は、高校（生徒コードで管理される）・学年・仮アカウントを作り、
// 3つの登録のパスとログインのルートを用意します。
func newRegistrationFlowEnv(t *testing.T) *registrationFlowEnv {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.Users)

	tx := testdb.Begin(t, db)
	suffix := testdb.Unique(t)
	env := &registrationFlowEnv{
		tx: tx, notifier: &flowNotifier{},
		schoolCode: "S" + strings.ToUpper(suffix), oldEmail: "provisional" + suffix + "@example.com",
	}

	prefecture := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + suffix})
	env.highSchoolID = testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"name": "高校" + suffix, "prefecture_id": prefecture, "school_code": env.schoolCode,
		"csv_managed": true,
	})
	env.gradeID = testdb.Insert(t, tx, testdb.Grades, map[string]any{
		"high_school_id": env.highSchoolID, "year": 1,
	})
	env.provisional = testdb.Insert(t, tx, testdb.Users, map[string]any{
		"email": env.oldEmail, "encrypted_password": "provisional-hash", "jti": "jti-" + suffix,
		"user_role_id": flowRoleID(t, tx, studentRoleName), "high_school_id": env.highSchoolID,
		"grade_id": env.gradeID, "student_number": env.studentNumber(), "password_reset_required": true,
	})

	env.router = newRegistrationFlowRouter(tx, env.notifier)

	return env
}

func (e *registrationFlowEnv) studentNumber() string { return e.schoolCode + "-0001" }

// flowRoleID は、user_roles.name が一意なため、既にあるロールはそのIDを返します。
func flowRoleID(t *testing.T, tx *gorm.DB, name int) uint {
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

func newRegistrationFlowRouter(
	db *gorm.DB,
	notifier usecase.AccountActivationNotifier,
) *gin.Engine {
	master := masterdata.NewContext(db, slog.New(slog.DiscardHandler))
	highSchools := contextadapter.NewHighSchoolDirectory(master)
	grades := contextadapter.NewGradeDirectory(master)
	accounts := gormrepo.NewAccountRepository(db)
	roles := gormrepo.NewUserRoleRepository(db)
	hasher := security.NewBcryptPasswordHasher()
	transactions := gormtx.NewTransactionManager(db)
	assembler := usecase.NewUserDetailAssembler(
		highSchools, grades, fakeProfiles{}, fakeTeacherPermissions{},
	)

	register := usecase.NewRegisterUseCase(
		roles, highSchools, grades, accounts,
		&service.RegistrationEligibilityPolicy{}, &service.ProvisionalAccountActivationPolicy{},
		hasher, transactions, assembler, notifier,
	)
	login := usecase.NewLoginUseCase(
		accounts, roles, service.NewCredentialVerificationService(hasher),
		security.NewJWTTokenIssuer(registrationFlowSecretKey), assembler,
	)
	logout := usecase.NewLogoutUseCase(accounts, security.NewSecureTokenGenerator(), transactions)

	registration := handler.NewRegistrationHandler(register)
	session := handler.NewSessionHandler(login, logout, false)

	router := newTestEngine()
	router.POST(studentSignUpPath, registration.SignUp)
	router.POST(teacherSignUpPath, registration.SignUp)
	router.POST(adminSignUpPath, registration.SignUp)
	router.POST(loginPath, session.Login)

	return router
}

func (e *registrationFlowEnv) login(email, password string) int {
	body := `{"email":"` + email + `","password":"` + password + `"}`

	return do(e.router, http.MethodPost, loginPath, body).Code
}

func TestRegistrationFlow(t *testing.T) {
	t.Run("生徒コードで有効化したアカウントでログインできる", testRegistrationFlowActivation)
	t.Run("通常登録した教員でログインできる", testRegistrationFlowTeacher)
}

// 生徒コードで有効化したアカウントでログインできる
func testRegistrationFlowActivation(t *testing.T) {
	env := newRegistrationFlowEnv(t)
	newEmail := "activated" + testdb.Unique(t) + "@example.com"
	fields := map[string]any{
		"email": newEmail, "password": registrationFlowPassword,
		"password_confirmation": registrationFlowPassword, "name": "山田太郎", "name_kana": "ヤマダタロウ",
		"user_role_name": "student", "high_school_id": env.highSchoolID,
		"student_number": env.studentNumber(),
	}

	w := do(env.router, http.MethodPost, studentSignUpPath, signUpBody(t, fields))

	requireStatus(t, w, http.StatusCreated)

	got := decode(t, w)
	if got["id"] != float64(env.provisional) || got["email"] != newEmail ||
		got["account_linked"] != true {
		t.Errorf("body id=%v email=%v account_linked=%v, want 仮アカウント%d・%s・true",
			got["id"], got["email"], got["account_linked"], env.provisional, newEmail)
	}

	if status := env.login(newEmail, registrationFlowPassword); status != http.StatusOK {
		t.Errorf("新しいメールアドレスでのログイン status = %d, want 200", status)
	}

	if status := env.login(env.oldEmail, registrationFlowPassword); status != http.StatusUnauthorized {
		t.Errorf("元のメールアドレスでのログイン status = %d, want 401", status)
	}

	if len(env.notifier.mails) != 1 || env.notifier.mails[0].OriginalEmail != env.oldEmail ||
		env.notifier.mails[0].NewEmail != newEmail {
		t.Errorf("通知 = %+v, want 元のメールアドレス宛の1件", env.notifier.mails)
	}

	again := do(env.router, http.MethodPost, studentSignUpPath, signUpBody(t, fields))
	requireStatus(t, again, http.StatusUnprocessableEntity)
}

// 通常登録した教員でログインできる
func testRegistrationFlowTeacher(t *testing.T) {
	env := newRegistrationFlowEnv(t)
	flowRoleID(t, env.tx, teacherRoleName)
	email := "teacher" + testdb.Unique(t) + "@example.com"
	fields := map[string]any{
		"email": email, "password": registrationFlowPassword,
		"password_confirmation": registrationFlowPassword, "user_role_name": "teacher",
		"high_school_id": env.highSchoolID, "grade_id": env.gradeID,
	}

	w := do(env.router, http.MethodPost, teacherSignUpPath, signUpBody(t, fields))

	requireStatus(t, w, http.StatusCreated)

	got := decode(t, w)
	grade, _ := got["grade"].(map[string]any)
	if got["email"] != email || grade["id"] != float64(env.gradeID) {
		t.Errorf("body email=%v grade=%v, want %s・学年%d", got["email"], got["grade"], email, env.gradeID)
	}

	if status := env.login(email, registrationFlowPassword); status != http.StatusOK {
		t.Errorf("ログイン status = %d, want 200", status)
	}

	if len(env.notifier.mails) != 0 {
		t.Errorf("通知 %d件, want 0件（通常登録では送らない）", len(env.notifier.mails))
	}

	duplicate := do(env.router, http.MethodPost, teacherSignUpPath, signUpBody(t, fields))
	requireStatus(t, duplicate, http.StatusUnprocessableEntity)
}
