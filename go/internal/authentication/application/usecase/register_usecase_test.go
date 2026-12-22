package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

const (
	registerPassword    = "secret123"
	registerNewEmail    = "new@example.com"
	registerOldEmail    = "taro@example.com"
	registerSchoolID    = uint(10)
	registerGradeID     = uint(20)
	registerSchoolCode  = "ABC"
	registerStudentCode = "ABC-001"
	registerProvisional = uint(7)
	studentRoleID       = uint(1)
	teacherRoleRegID    = uint(2)
	adminRoleID         = uint(3)
	wrongStudentCodeMsg = "生徒コードが正しくありません"
)

// registerTx は、トランザクションの開始・終了を記録する transaction.TransactionManager の偽物です。
type registerTx struct {
	calls     int
	completed bool
	active    bool
	err       error
}

func (f *registerTx) WithinTransaction(
	ctx context.Context, fn func(ctx context.Context) error,
) error {
	f.calls++

	if f.err != nil {
		return f.err
	}

	f.active = true
	defer func() { f.active = false }()

	if err := fn(context.WithValue(ctx, inTxKey{}, true)); err != nil {
		return err
	}

	f.completed = true

	return nil
}

func inTx(ctx context.Context) bool { return ctx.Value(inTxKey{}) != nil }

// registerRoles は、student=1・teacher=2・admin=3 のロールを持つ UserRoleRepository の偽物です。
type registerRoles struct{}

func (registerRoles) FindByName(_ context.Context, name string) (uint, bool, error) {
	ids := map[string]uint{
		valueobject.RoleNameStudent: studentRoleID,
		valueobject.RoleNameTeacher: teacherRoleRegID,
		valueobject.RoleNameAdmin:   adminRoleID,
	}
	id, found := ids[name]

	return id, found, nil
}

func (registerRoles) FindByID(context.Context, uint) (string, bool, error) { return "", false, nil }

// registerHighSchools は、高校の参照結果と、呼び出しがトランザクション内かを記録する偽物です。
type registerHighSchools struct {
	summary application.HighSchoolSummary
	found   bool
	err     error
	calls   int
	inTx    bool
}

func (f *registerHighSchools) ExistsHighSchool(context.Context, uint) (bool, error) {
	return f.found, nil
}

func (f *registerHighSchools) FindHighSchoolByID(
	ctx context.Context, _ uint,
) (application.HighSchoolSummary, bool, error) {
	f.calls++
	f.inTx = f.inTx || inTx(ctx)

	return f.summary, f.found, f.err
}

// registerGrades は、学年が高校に属するかと、呼び出しがトランザクション内かを記録する偽物です。
type registerGrades struct {
	exists        bool
	err           error
	calls         int
	inTx          bool
	gotHighSchool uint
	gotGrade      uint
}

func (f *registerGrades) ExistsGradeInHighSchool(
	ctx context.Context, highSchoolID, gradeID uint,
) (bool, error) {
	f.calls++
	f.inTx = f.inTx || inTx(ctx)
	f.gotHighSchool, f.gotGrade = highSchoolID, gradeID

	return f.exists, f.err
}

func (f *registerGrades) FindGradeByID(
	context.Context, uint,
) (application.GradeSummary, bool, error) {
	return application.GradeSummary{}, false, nil
}

// registerAccounts は、登録・有効化で使う AccountRepository の偽物です。
// 仮アカウントが無いとき、本物と同じく FindByStudentNumber は ErrAccountNotFound を返します。
type registerAccounts struct {
	provisional *entity.Account
	findErr     error
	createErr   error
	activateErr error

	findCalls     int
	findInTx      bool
	gotNumber     string
	createCalls   int
	createInTx    bool
	createParams  repository.CreateAccountParams
	activateCalls int
	activateInTx  bool
	activateID    uint
	activateParam repository.ActivateAccountParams
}

func (f *registerAccounts) FindByStudentNumber(
	ctx context.Context, number string,
) (*entity.Account, error) {
	f.findCalls++
	f.findInTx = inTx(ctx)
	f.gotNumber = number

	if f.findErr != nil {
		return nil, f.findErr
	}

	if f.provisional == nil {
		return nil, domainerrors.ErrAccountNotFound
	}

	return f.provisional, nil
}

func (f *registerAccounts) Create(
	ctx context.Context, params repository.CreateAccountParams,
) (*entity.Account, error) {
	f.createCalls++
	f.createInTx = inTx(ctx)
	f.createParams = params

	if f.createErr != nil {
		return nil, f.createErr
	}

	return entity.NewAccount(entity.NewAccountInput{
		ID: 100, Email: params.Email, PasswordHash: params.PasswordHash, UserRoleID: params.UserRoleID,
		JTI: "jti-new", HighSchoolID: params.HighSchoolID, GradeID: params.GradeID,
	})
}

func (f *registerAccounts) ActivateProvisionalAccount(
	ctx context.Context, id uint, params repository.ActivateAccountParams,
) error {
	f.activateCalls++
	f.activateInTx = inTx(ctx)
	f.activateID = id
	f.activateParam = params

	return f.activateErr
}

func (*registerAccounts) FindByID(context.Context, uint) (*entity.Account, error) {
	return nil, nil
}

func (*registerAccounts) FindByEmail(context.Context, valueobject.Email) (*entity.Account, error) {
	return nil, nil
}

func (*registerAccounts) FindByResetToken(context.Context, string) (*entity.Account, error) {
	return nil, nil
}

func (*registerAccounts) UpdateJTI(context.Context, uint, string) error { return nil }

func (*registerAccounts) SaveResetToken(context.Context, uint, string, time.Time) error {
	return nil
}

func (*registerAccounts) UpdatePasswordAndConsumeResetToken(
	context.Context, uint, string, string, bool,
) (bool, error) {
	return false, nil
}

// failingHasher は、Hash が常に失敗する service.PasswordHasher の偽物です。
type failingHasher struct{ err error }

func (f failingHasher) Hash(string) (string, error) { return "", f.err }

func (failingHasher) Verify(string, string) (bool, error) { return false, nil }

// txAwareHasher は、Hash がトランザクションの実行中に呼ばれたかを記録する service.PasswordHasher の偽物です。
type txAwareHasher struct {
	tx         *registerTx
	calls      int
	calledInTx bool
	fakeHasher
}

func (h *txAwareHasher) Hash(raw string) (string, error) {
	h.calls++
	h.calledInTx = h.calledInTx || h.tx.active

	return h.fakeHasher.Hash(raw)
}

// registerNotifier は、通知の内容と、呼び出しの時点を記録する偽物です。
type registerNotifier struct {
	tx  *registerTx
	err error

	calls            int
	got              usecase.AccountActivationMail
	inTx             bool
	txCompletedAtRun bool
}

func (f *registerNotifier) NotifyAccountActivated(
	ctx context.Context, mail usecase.AccountActivationMail,
) error {
	f.calls++
	f.got = mail
	f.inTx = inTx(ctx)
	f.txCompletedAtRun = f.tx.completed

	return f.err
}

type registerFixture struct {
	roles       *registerRoles
	highSchools *registerHighSchools
	grades      *registerGrades
	accounts    *registerAccounts
	tx          *registerTx
	notifier    *registerNotifier
	useCase     *usecase.RegisterUseCase
	assembler   *usecase.UserDetailAssembler
}

// newRegisterFixture は、高校（ID 10・学校コード ABC・csv_managed）と、その高校に属する学年（ID 20）、
// 仮アカウント（ID 7・生徒コード ABC-001・元のメールアドレス taro@example.com）を用意します。
func newRegisterFixture(t *testing.T) *registerFixture {
	t.Helper()

	provisional := newAccount(t, func(in *entity.NewAccountInput) {
		in.ID = registerProvisional
		in.UserRoleID = studentRoleID
		in.HighSchoolID = ptr(registerSchoolID)
		in.PasswordResetRequired = true
		in.StudentNumber = mustStudentNumber(t, registerStudentCode)
	})
	tx := &registerTx{}
	f := &registerFixture{
		roles: &registerRoles{},
		highSchools: &registerHighSchools{
			summary: application.HighSchoolSummary{
				ID: registerSchoolID, Name: "第一高校", SchoolCode: registerSchoolCode, CSVManaged: true,
			},
			found: true,
		},
		grades:   &registerGrades{exists: true},
		accounts: &registerAccounts{provisional: provisional},
		tx:       tx,
		notifier: &registerNotifier{tx: tx},
	}
	f.useCase = usecase.NewRegisterUseCase(
		f.roles, f.highSchools, f.grades, f.accounts,
		&service.RegistrationEligibilityPolicy{}, &service.ProvisionalAccountActivationPolicy{},
		fakeHasher{}, f.tx, newAssemblerFixture().assembler, f.notifier,
	)
	f.assembler = newAssemblerFixture().assembler

	return f
}

// withHasher は、パスワードのハッシュ化を差し替えた UseCase に取り替えます。
func (f *registerFixture) withHasher(hasher service.PasswordHasher) *registerFixture {
	f.useCase = usecase.NewRegisterUseCase(
		f.roles, f.highSchools, f.grades, f.accounts,
		&service.RegistrationEligibilityPolicy{}, &service.ProvisionalAccountActivationPolicy{},
		hasher, f.tx, f.assembler, f.notifier,
	)

	return f
}

// nonCSV は、高校を生徒コードで管理されない高校にします。
func (f *registerFixture) nonCSV() *registerFixture {
	f.highSchools.summary.CSVManaged = false

	return f
}

func baseCommand(roleName string) dto.RegisterCommand {
	return dto.RegisterCommand{
		Email: registerNewEmail, Password: registerPassword, PasswordConfirmation: registerPassword,
		Name: "山田太郎", NameKana: "ヤマダタロウ", RoleName: roleName,
		HighSchoolID: ptr(registerSchoolID), GradeID: ptr(registerGradeID),
	}
}

// activationCommand は、仮アカウントを有効化する生徒のコマンドです（学年は送りません）。
func activationCommand() dto.RegisterCommand {
	cmd := baseCommand(valueobject.RoleNameStudent)
	cmd.GradeID = nil
	cmd.StudentNumber = ptr(registerStudentCode)

	return cmd
}

func (f *registerFixture) execute(t *testing.T, cmd dto.RegisterCommand) dto.RegisterResult {
	t.Helper()

	result, err := f.useCase.Execute(context.Background(), cmd)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	return result
}

// requireUnprocessable は、err が422のAppErrorで、本文の errors が wantMessages であることを確かめます。
func requireUnprocessable(t *testing.T, err error, wantMessages ...string) {
	t.Helper()

	var appErr apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %v, want AppError", err)
	}

	if appErr.StatusCode() != 422 {
		t.Errorf("StatusCode() = %d, want 422", appErr.StatusCode())
	}

	var msgs apperror.Messages
	if !errors.As(err, &msgs) {
		t.Fatalf("error = %v, want Messages を持つ", err)
	}

	if !reflect.DeepEqual(msgs.Messages(), wantMessages) {
		t.Errorf("Messages() = %v, want %v", msgs.Messages(), wantMessages)
	}
}

// requireDomainError は、err が422で、本文が sentinel の文言であり、errors.Is で sentinel を辿れることを確かめます。
func requireDomainError(t *testing.T, err, sentinel error) {
	t.Helper()

	requireUnprocessable(t, err, sentinel.Error())

	if !errors.Is(err, sentinel) {
		t.Errorf("errors.Is(err, %v) = false, want true", sentinel)
	}
}

func TestRegisterUseCase_Execute(t *testing.T) {
	runNormalRegistrationCases(t)
	runActivationCases(t)
}

func runNormalRegistrationCases(t *testing.T) {
	t.Helper()

	t.Run("通常登録でstudentが作成される", testRegisterStudent)
	t.Run("通常登録でteacherが作成される", testRegisterTeacher)
	t.Run("通常登録でadminが作成される", testRegisterAdmin)
	t.Run("通常登録でパスワードがハッシュ化されて作成される", testRegisterHashesPassword)
	t.Run("通知先がnilだとコンストラクタがpanicする", testNewRegisterUseCaseNilNotifier)
	t.Run("生徒が空白だけの生徒コードを送っても通常登録になる", testRegisterBlankStudentNumber)
	t.Run("csv_managed校の生徒が空白だけの生徒コードを送るとErrRegistrationRequirementNotMet",
		testRegisterBlankStudentNumberCSV)
	t.Run("管理者は高校・学年を送っても保存されない", testRegisterAdminDropsSchool)
	t.Run("生徒以外が生徒コードを送っても通常登録になる", testRegisterNonStudentIgnoresStudentNumber)
	t.Run("パスワード確認不一致でErrPasswordConfirmationMismatch", testRegisterPasswordMismatch)
	t.Run("パスワードの文字数の不正でErrPasswordTooShortとErrPasswordTooLong", testRegisterPasswordLength)
	t.Run("不正なロール名でErrInvalidRole", testRegisterInvalidRole)
	t.Run("メールアドレスの形式不正で422", testRegisterInvalidEmail)
	t.Run("ロール別必須項目の欠如でErrRegistrationRequirementNotMet", testRegisterRequirementMissing)
	t.Run("高校が実在しないとErrHighSchoolNotFound", testRegisterHighSchoolNotFound)
	t.Run("学年が選択した高校に属さないとErrGradeNotFound", testRegisterGradeNotInSchool)
	t.Run("メールアドレス重複でErrEmailAlreadyTaken", testRegisterEmailTaken)
	t.Run("高校・学年の参照はトランザクションの外で行われる", testRegisterLookupsOutsideTx)
	t.Run("Domain Errorが422のAppErrorに変換される", testRegisterDomainErrorToUnprocessable)
	t.Run("想定外のエラーは422にせず返す", testRegisterUnexpectedError)
	t.Run("Domain Errorの本文が現行のユーザー向けの文言になる", testRegisterDomainErrorMessages)
	t.Run("通常登録の高校・学年・ハッシュ化・トランザクションのエラーは422にせず返す", testRegisterDependencyErrors)
}

// 通常登録でstudentが作成される
func testRegisterStudent(t *testing.T) {
	f := newRegisterFixture(t).nonCSV()

	result := f.execute(t, baseCommand(valueobject.RoleNameStudent))

	if f.accounts.createCalls != 1 || f.accounts.findCalls != 0 {
		t.Errorf("Create %d回・FindByStudentNumber %d回, want 1回・0回",
			f.accounts.createCalls, f.accounts.findCalls)
	}

	want := repository.CreateAccountParams{
		Email: f.accounts.createParams.Email, PasswordHash: "hashed:" + registerPassword,
		UserRoleID: studentRoleID, HighSchoolID: ptr(registerSchoolID), GradeID: ptr(registerGradeID),
		Name: "山田太郎", NameKana: "ヤマダタロウ",
	}
	if !reflect.DeepEqual(f.accounts.createParams, want) {
		t.Errorf("Create params = %+v, want %+v", f.accounts.createParams, want)
	}

	user := result.User
	if result.Activated || user.AccountID != 100 || user.RoleName != valueobject.RoleNameStudent ||
		user.Email != registerNewEmail {
		t.Errorf("result = %+v, want 作成した生徒（Activated=false）", result)
	}

	if f.grades.gotHighSchool != registerSchoolID || f.grades.gotGrade != registerGradeID {
		t.Errorf("学年の確認 = (%d, %d), want (%d, %d)",
			f.grades.gotHighSchool, f.grades.gotGrade, registerSchoolID, registerGradeID)
	}
}

// 通常登録でteacherが作成される
func testRegisterTeacher(t *testing.T) {
	f := newRegisterFixture(t)

	result := f.execute(t, baseCommand(valueobject.RoleNameTeacher))

	if f.accounts.createCalls != 1 || f.accounts.createParams.UserRoleID != teacherRoleRegID {
		t.Errorf("Create %d回・ロールID %d, want 1回・%d", f.accounts.createCalls,
			f.accounts.createParams.UserRoleID, teacherRoleRegID)
	}

	if result.Activated || result.User.RoleName != valueobject.RoleNameTeacher {
		t.Errorf("result = %+v, want 教員（Activated=false）", result)
	}
}

// 通常登録でadminが作成される
func testRegisterAdmin(t *testing.T) {
	f := newRegisterFixture(t)
	cmd := baseCommand(valueobject.RoleNameAdmin)
	cmd.HighSchoolID, cmd.GradeID = nil, nil

	result := f.execute(t, cmd)

	if f.accounts.createCalls != 1 || f.accounts.createParams.UserRoleID != adminRoleID {
		t.Errorf("Create %d回・ロールID %d, want 1回・%d", f.accounts.createCalls,
			f.accounts.createParams.UserRoleID, adminRoleID)
	}

	if result.User.RoleName != valueobject.RoleNameAdmin {
		t.Errorf("RoleName = %q, want admin", result.User.RoleName)
	}
}

// 通常登録でパスワードがハッシュ化されて作成される
func testRegisterHashesPassword(t *testing.T) {
	f := newRegisterFixture(t)

	f.execute(t, baseCommand(valueobject.RoleNameTeacher))

	if got := f.accounts.createParams.PasswordHash; got != "hashed:"+registerPassword {
		t.Errorf("PasswordHash = %q, want %q", got, "hashed:"+registerPassword)
	}
}

// 生徒が空白だけの生徒コードを送っても通常登録になる
func testRegisterBlankStudentNumber(t *testing.T) {
	for _, blank := range []string{"", " ", "　", " \t\n"} {
		f := newRegisterFixture(t).nonCSV()
		cmd := baseCommand(valueobject.RoleNameStudent)
		cmd.StudentNumber = ptr(blank)

		result := f.execute(t, cmd)

		if result.Activated || f.accounts.findCalls != 0 || f.accounts.createCalls != 1 {
			t.Errorf("生徒コード %q: Activated=%v・Find %d回・Create %d回, want 通常登録（false・0回・1回）",
				blank, result.Activated, f.accounts.findCalls, f.accounts.createCalls)
		}
	}
}

// csv_managed校の生徒が空白だけの生徒コードを送るとErrRegistrationRequirementNotMet
func testRegisterBlankStudentNumberCSV(t *testing.T) {
	for _, blank := range []string{"", " ", "　"} {
		f := newRegisterFixture(t)
		cmd := baseCommand(valueobject.RoleNameStudent)
		cmd.StudentNumber = ptr(blank)

		_, err := f.useCase.Execute(context.Background(), cmd)

		if !errors.Is(err, domainerrors.ErrRegistrationRequirementNotMet) ||
			f.accounts.findCalls != 0 || f.accounts.createCalls != 0 {
			t.Errorf("生徒コード %q: error = %v・Find %d回・Create %d回, want NotMet・0回・0回",
				blank, err, f.accounts.findCalls, f.accounts.createCalls)
		}
	}
}

// 管理者は高校・学年を送っても保存されない
func testRegisterAdminDropsSchool(t *testing.T) {
	f := newRegisterFixture(t)

	f.execute(t, baseCommand(valueobject.RoleNameAdmin))

	params := f.accounts.createParams
	if params.HighSchoolID != nil || params.GradeID != nil {
		t.Errorf("Create の高校・学年 = (%v, %v), want (nil, nil)", params.HighSchoolID, params.GradeID)
	}

	if f.highSchools.calls != 0 || f.grades.calls != 0 {
		t.Errorf("高校 %d回・学年 %d回の参照, want 0回", f.highSchools.calls, f.grades.calls)
	}
}

// 生徒以外が生徒コードを送っても通常登録になる
func testRegisterNonStudentIgnoresStudentNumber(t *testing.T) {
	f := newRegisterFixture(t)
	cmd := baseCommand(valueobject.RoleNameTeacher)
	cmd.StudentNumber = ptr(registerStudentCode)

	result := f.execute(t, cmd)

	created := f.accounts.createCalls == 1 && f.accounts.findCalls == 0 && f.notifier.calls == 0
	if result.Activated || !created {
		t.Errorf("Activated=%v・Create %d回・Find %d回・通知 %d回, want 通常登録",
			result.Activated, f.accounts.createCalls, f.accounts.findCalls, f.notifier.calls)
	}
}

// パスワード確認不一致でErrPasswordConfirmationMismatch
func testRegisterPasswordMismatch(t *testing.T) {
	f := newRegisterFixture(t)
	cmd := baseCommand(valueobject.RoleNameTeacher)
	cmd.PasswordConfirmation = "different123"

	_, err := f.useCase.Execute(context.Background(), cmd)

	requireDomainError(t, err, domainerrors.ErrPasswordConfirmationMismatch)

	if f.accounts.createCalls != 0 {
		t.Errorf("Create %d回, want 0回", f.accounts.createCalls)
	}
}

// パスワードの文字数の不正でErrPasswordTooShortとErrPasswordTooLong
func testRegisterPasswordLength(t *testing.T) {
	f := newRegisterFixture(t)

	short := baseCommand(valueobject.RoleNameTeacher)
	short.Password, short.PasswordConfirmation = "12345", "12345"

	_, err := f.useCase.Execute(context.Background(), short)
	requireDomainError(t, err, domainerrors.ErrPasswordTooShort)

	long := baseCommand(valueobject.RoleNameTeacher)
	long.Password = strings.Repeat("a", 129)
	long.PasswordConfirmation = long.Password

	_, err = f.useCase.Execute(context.Background(), long)
	requireDomainError(t, err, domainerrors.ErrPasswordTooLong)
}

// 不正なロール名でErrInvalidRole
func testRegisterInvalidRole(t *testing.T) {
	f := newRegisterFixture(t)

	_, err := f.useCase.Execute(context.Background(), baseCommand("guardian"))

	requireDomainError(t, err, domainerrors.ErrInvalidRole)
}

// メールアドレスの形式不正で422
func testRegisterInvalidEmail(t *testing.T) {
	f := newRegisterFixture(t)
	cmd := baseCommand(valueobject.RoleNameTeacher)
	cmd.Email = "not-an-email"

	_, err := f.useCase.Execute(context.Background(), cmd)

	requireUnprocessable(t, err, "メールアドレスの形式が正しくありません")

	var fieldErr apperror.FieldErrorer
	if !errors.As(err, &fieldErr) || !reflect.DeepEqual(fieldErr.Fields(), []apperror.FieldError{
		{Field: "email", Message: "メールアドレスの形式が正しくありません"},
	}) {
		t.Errorf("Fields() = %v, want email の1件", fieldErr)
	}

	if f.accounts.createCalls != 0 {
		t.Errorf("Create %d回, want 0回", f.accounts.createCalls)
	}
}

// ロール別必須項目の欠如でErrRegistrationRequirementNotMet
func testRegisterRequirementMissing(t *testing.T) {
	noHighSchool := func(c *dto.RegisterCommand) { c.HighSchoolID = nil }
	noGrade := func(c *dto.RegisterCommand) { c.GradeID = nil }
	keep := func(*dto.RegisterCommand) {}

	tests := []struct {
		name   string
		role   string
		csv    bool
		mutate func(*dto.RegisterCommand)
	}{
		{"studentで高校が未指定", valueobject.RoleNameStudent, false, noHighSchool},
		{"teacherで高校が未指定", valueobject.RoleNameTeacher, false, noHighSchool},
		{"studentで学年が未指定", valueobject.RoleNameStudent, false, noGrade},
		{"teacherで学年が未指定", valueobject.RoleNameTeacher, false, noGrade},
		{"csv_managed校のstudentで生徒コードが無い", valueobject.RoleNameStudent, true, keep},
	}

	for _, tt := range tests {
		f := newRegisterFixture(t)
		f.highSchools.summary.CSVManaged = tt.csv
		cmd := baseCommand(tt.role)
		tt.mutate(&cmd)

		_, err := f.useCase.Execute(context.Background(), cmd)

		if !errors.Is(err, domainerrors.ErrRegistrationRequirementNotMet) || f.accounts.createCalls != 0 {
			t.Errorf("%s: error = %v・Create %d回, want ErrRegistrationRequirementNotMet・0回",
				tt.name, err, f.accounts.createCalls)
		}
	}
}

// 高校が実在しないとErrHighSchoolNotFound
func testRegisterHighSchoolNotFound(t *testing.T) {
	f := newRegisterFixture(t)
	f.highSchools.found = false

	_, err := f.useCase.Execute(context.Background(), baseCommand(valueobject.RoleNameTeacher))

	requireDomainError(t, err, domainerrors.ErrHighSchoolNotFound)
}

// 学年が選択した高校に属さないとErrGradeNotFound
func testRegisterGradeNotInSchool(t *testing.T) {
	f := newRegisterFixture(t)
	f.grades.exists = false

	_, err := f.useCase.Execute(context.Background(), baseCommand(valueobject.RoleNameTeacher))

	requireDomainError(t, err, domainerrors.ErrGradeNotFound)
}

// メールアドレス重複でErrEmailAlreadyTaken
func testRegisterEmailTaken(t *testing.T) {
	f := newRegisterFixture(t)
	f.accounts.createErr = domainerrors.ErrEmailAlreadyTaken

	_, err := f.useCase.Execute(context.Background(), baseCommand(valueobject.RoleNameTeacher))

	requireDomainError(t, err, domainerrors.ErrEmailAlreadyTaken)
}

// 高校・学年の参照はトランザクションの外で行われる
func testRegisterLookupsOutsideTx(t *testing.T) {
	f := newRegisterFixture(t)

	f.execute(t, baseCommand(valueobject.RoleNameTeacher))

	if f.highSchools.calls == 0 || f.grades.calls == 0 {
		t.Fatalf("高校 %d回・学年 %d回の参照, want 1回以上", f.highSchools.calls, f.grades.calls)
	}

	if f.highSchools.inTx || f.grades.inTx {
		t.Errorf("参照がトランザクション内: 高校=%v 学年=%v, want 外", f.highSchools.inTx, f.grades.inTx)
	}

	if !f.accounts.createInTx {
		t.Error("Create がトランザクション内で実行されていない")
	}
}

// Domain Errorが422のAppErrorに変換される
func testRegisterDomainErrorToUnprocessable(t *testing.T) {
	f := newRegisterFixture(t)
	f.accounts.createErr = domainerrors.ErrEmailAlreadyTaken

	_, err := f.useCase.Execute(context.Background(), baseCommand(valueobject.RoleNameTeacher))

	var fieldErr apperror.FieldErrorer
	if !errors.As(err, &fieldErr) {
		t.Fatalf("error = %v, want Fields を持つ", err)
	}

	want := []apperror.FieldError{{Field: "", Message: domainerrors.ErrEmailAlreadyTaken.Error()}}
	if !reflect.DeepEqual(fieldErr.Fields(), want) {
		t.Errorf("Fields() = %v, want %v", fieldErr.Fields(), want)
	}
}

// 想定外のエラーは422にせず返す
func testRegisterUnexpectedError(t *testing.T) {
	f := newRegisterFixture(t)
	cause := errors.New("db down")
	f.accounts.createErr = cause

	_, err := f.useCase.Execute(context.Background(), baseCommand(valueobject.RoleNameTeacher))

	var appErr apperror.AppError
	if errors.As(err, &appErr) || !errors.Is(err, cause) {
		t.Errorf("error = %v, want AppError でなく %v を含む", err, cause)
	}
}

func runActivationCases(t *testing.T) {
	t.Helper()

	t.Run("有効化で正しい生徒コード・学校コードなら成功する", testActivateSuccess)
	t.Run("有効化でActivatedがtrueになる", testActivateSetsActivated)
	t.Run("有効化で生徒コードで仮アカウントが検索される", testActivateFindsByStudentNumber)
	t.Run("有効化で選択高校のSchoolCodeが照合に使われる", testActivateUsesSchoolCode)
	t.Run("有効化でActivatedAtが現在時刻で永続化される", testActivatePersistsActivatedAt)
	t.Run("有効化で入力内容が永続化される", testActivatePersistsInput)
	t.Run("有効化後のUserDetailのemailが新しいアドレスになる", testActivateUserDetailEmail)
	t.Run("有効化の検索から永続化までが1つのトランザクションで行われる", testActivateInTransaction)
	t.Run("有効化の成功時に通知が呼ばれる", testActivateNotifies)
	t.Run("通知が元のメールアドレス宛の内容で呼ばれる", testActivateNotificationContent)
	t.Run("通知はトランザクション確定後に呼ばれる", testActivateNotifiesAfterCommit)
	t.Run("通知がエラーを返しても有効化は成功する", testActivateNotifyErrorIgnored)
	t.Run("有効化で仮アカウント不存在はErrProvisionalAccountNotFound", testActivateNotFound)
	t.Run("有効化で有効化済みはErrProvisionalAccountAlreadyActivated", testActivateAlreadyActivated)
	t.Run("有効化で学校コード不一致はErrStudentNumberSchoolMismatch", testActivateSchoolCodeMismatch)
	t.Run("有効化で仮アカウントの所属高校が違うとErrStudentNumberSchoolMismatch", testActivateAccountSchoolMismatch)
	t.Run("生徒コードの不存在・学校不一致の本文が生徒コードが正しくありません", testActivateWrongStudentNumberMessage)
	t.Run("有効化で生徒コードの形式が不正なら422", testActivateInvalidStudentNumber)
	t.Run("有効化で氏名が空なら422", testActivateBlankName)
	t.Run("有効化で高校が未指定ならErrRegistrationRequirementNotMet", testActivateHighSchoolMissing)
	t.Run("有効化で高校が実在しないとErrHighSchoolNotFound", testActivateHighSchoolNotFound)
	t.Run("有効化でメールアドレス重複ならErrEmailAlreadyTaken", testActivateEmailTaken)
	t.Run("有効化のパスワードのハッシュ化はトランザクションの外で行われる", testActivateHashesOutsideTx)
	t.Run("永続化の時点で有効化済みならErrProvisionalAccountAlreadyActivated", testActivateRaceAlreadyActivated)
	t.Run("有効化に失敗したら通知しない", testActivateFailureDoesNotNotify)
	t.Run("有効化の検索・高校・ハッシュ化のエラーは422にせず返す", testActivateDependencyErrors)
	t.Run("ロール無し", testActivateRoleMissing)
}

// 有効化で正しい生徒コード・学校コードなら成功する
func testActivateSuccess(t *testing.T) {
	f := newRegisterFixture(t)

	result := f.execute(t, activationCommand())

	if f.accounts.activateCalls != 1 || f.accounts.createCalls != 0 {
		t.Errorf("Activate %d回・Create %d回, want 1回・0回", f.accounts.activateCalls, f.accounts.createCalls)
	}

	user := result.User
	if user.AccountID != registerProvisional || user.RoleName != valueobject.RoleNameStudent {
		t.Errorf("result.User = %+v, want 仮アカウント(ID %d)の生徒", result.User, registerProvisional)
	}
}

// 有効化でActivatedがtrueになる
func testActivateSetsActivated(t *testing.T) {
	f := newRegisterFixture(t)

	if result := f.execute(t, activationCommand()); !result.Activated {
		t.Error("Activated = false, want true")
	}
}

// 有効化で生徒コードで仮アカウントが検索される
func testActivateFindsByStudentNumber(t *testing.T) {
	f := newRegisterFixture(t)

	f.execute(t, activationCommand())

	if f.accounts.findCalls != 1 || f.accounts.gotNumber != registerStudentCode {
		t.Errorf("FindByStudentNumber = %d回・%q, want 1回・%q",
			f.accounts.findCalls, f.accounts.gotNumber, registerStudentCode)
	}
}

// 有効化で選択高校のSchoolCodeが照合に使われる
func testActivateUsesSchoolCode(t *testing.T) {
	f := newRegisterFixture(t)
	f.highSchools.summary.SchoolCode = "XYZ"

	_, err := f.useCase.Execute(context.Background(), activationCommand())

	requireUnprocessable(t, err, wrongStudentCodeMsg)

	if !errors.Is(err, domainerrors.ErrStudentNumberSchoolMismatch) {
		t.Errorf("error = %v, want ErrStudentNumberSchoolMismatch", err)
	}
}

// 有効化でActivatedAtが現在時刻で永続化される
func testActivatePersistsActivatedAt(t *testing.T) {
	f := newRegisterFixture(t)
	before := time.Now()

	f.execute(t, activationCommand())

	got := f.accounts.activateParam.ActivatedAt
	if got.Before(before) || got.After(time.Now()) {
		t.Errorf("ActivatedAt = %v, want %v 以降の現在時刻", got, before)
	}

	activatedAt := f.accounts.provisional.ActivatedAt
	if activatedAt == nil || !activatedAt.Equal(got) {
		t.Errorf("Account.ActivatedAt = %v, want %v", activatedAt, got)
	}
}

// 有効化で入力内容が永続化される
func testActivatePersistsInput(t *testing.T) {
	f := newRegisterFixture(t)

	f.execute(t, activationCommand())

	got := f.accounts.activateParam
	if f.accounts.activateID != registerProvisional || got.Email.String() != registerNewEmail ||
		got.PasswordHash != "hashed:"+registerPassword || got.Name != "山田太郎" || got.NameKana != "ヤマダタロウ" {
		t.Errorf("Activate(%d, %+v), want 入力のメール・ハッシュ・氏名・氏名カナ", f.accounts.activateID, got)
	}
}

// 有効化後のUserDetailのemailが新しいアドレスになる
func testActivateUserDetailEmail(t *testing.T) {
	f := newRegisterFixture(t)

	result := f.execute(t, activationCommand())

	if result.User.Email != registerNewEmail {
		t.Errorf("User.Email = %q, want %q", result.User.Email, registerNewEmail)
	}
}

// 有効化の検索から永続化までが1つのトランザクションで行われる
func testActivateInTransaction(t *testing.T) {
	f := newRegisterFixture(t)

	f.execute(t, activationCommand())

	if f.tx.calls != 1 || !f.accounts.findInTx || !f.accounts.activateInTx {
		t.Errorf("トランザクション %d回・検索=%v・永続化=%v, want 1回・内・内",
			f.tx.calls, f.accounts.findInTx, f.accounts.activateInTx)
	}

	if f.highSchools.inTx {
		t.Error("高校の参照がトランザクション内で行われている")
	}
}

// 有効化の成功時に通知が呼ばれる
func testActivateNotifies(t *testing.T) {
	f := newRegisterFixture(t)

	f.execute(t, activationCommand())

	if f.notifier.calls != 1 {
		t.Errorf("通知 %d回, want 1回", f.notifier.calls)
	}
}

// 通知が元のメールアドレス宛の内容で呼ばれる
func testActivateNotificationContent(t *testing.T) {
	f := newRegisterFixture(t)

	f.execute(t, activationCommand())

	got := f.notifier.got
	if got.AccountID != registerProvisional || got.OriginalEmail != registerOldEmail ||
		got.NewEmail != registerNewEmail || got.ActivatedAt.IsZero() {
		t.Errorf("通知 = %+v, want ID %d・元 %s・新 %s・有効化日時あり",
			got, registerProvisional, registerOldEmail, registerNewEmail)
	}

	if !got.ActivatedAt.Equal(f.accounts.activateParam.ActivatedAt) {
		t.Errorf("通知の ActivatedAt = %v, want 永続化した %v",
			got.ActivatedAt, f.accounts.activateParam.ActivatedAt)
	}
}

// 通知はトランザクション確定後に呼ばれる
func testActivateNotifiesAfterCommit(t *testing.T) {
	f := newRegisterFixture(t)

	f.execute(t, activationCommand())

	if f.notifier.inTx || !f.notifier.txCompletedAtRun {
		t.Errorf("通知の時点: トランザクション内=%v・確定済み=%v, want 外・確定済み",
			f.notifier.inTx, f.notifier.txCompletedAtRun)
	}
}

// 通知がエラーを返しても有効化は成功する
func testActivateNotifyErrorIgnored(t *testing.T) {
	f := newRegisterFixture(t)
	f.notifier.err = errors.New("smtp down")

	result, err := f.useCase.Execute(context.Background(), activationCommand())
	if err != nil || !result.Activated {
		t.Errorf("Execute() = (Activated=%v, %v), want (true, nil)", result.Activated, err)
	}
}

// 有効化で仮アカウント不存在はErrProvisionalAccountNotFound
func testActivateNotFound(t *testing.T) {
	f := newRegisterFixture(t)
	f.accounts.provisional = nil

	_, err := f.useCase.Execute(context.Background(), activationCommand())

	requireUnprocessable(t, err, wrongStudentCodeMsg)

	if !errors.Is(err, domainerrors.ErrProvisionalAccountNotFound) {
		t.Errorf("error = %v, want ErrProvisionalAccountNotFound", err)
	}
}

// 有効化で有効化済みはErrProvisionalAccountAlreadyActivated
func testActivateAlreadyActivated(t *testing.T) {
	f := newRegisterFixture(t)
	f.accounts.provisional = newAccount(t, func(in *entity.NewAccountInput) {
		in.ID = registerProvisional
		in.UserRoleID = studentRoleID
		in.HighSchoolID = ptr(registerSchoolID)
		in.StudentNumber = mustStudentNumber(t, registerStudentCode)
		in.ActivatedAt = ptr(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	})

	_, err := f.useCase.Execute(context.Background(), activationCommand())

	requireDomainError(t, err, domainerrors.ErrProvisionalAccountAlreadyActivated)

	if f.accounts.activateCalls != 0 {
		t.Errorf("Activate %d回, want 0回", f.accounts.activateCalls)
	}
}

// 有効化で学校コード不一致はErrStudentNumberSchoolMismatch
func testActivateSchoolCodeMismatch(t *testing.T) {
	f := newRegisterFixture(t)
	cmd := activationCommand()
	cmd.StudentNumber = ptr("XYZ-001")

	_, err := f.useCase.Execute(context.Background(), cmd)

	requireUnprocessable(t, err, wrongStudentCodeMsg)

	if !errors.Is(err, domainerrors.ErrStudentNumberSchoolMismatch) || f.accounts.activateCalls != 0 {
		t.Errorf("error = %v・Activate %d回, want ErrStudentNumberSchoolMismatch・0回",
			err, f.accounts.activateCalls)
	}
}

// 有効化で仮アカウントの所属高校が違うとErrStudentNumberSchoolMismatch
func testActivateAccountSchoolMismatch(t *testing.T) {
	f := newRegisterFixture(t)
	f.accounts.provisional.HighSchoolID = ptr(uint(99))

	_, err := f.useCase.Execute(context.Background(), activationCommand())

	if !errors.Is(err, domainerrors.ErrStudentNumberSchoolMismatch) {
		t.Errorf("error = %v, want ErrStudentNumberSchoolMismatch", err)
	}
}

// 生徒コードの不存在・学校不一致の本文が生徒コードが正しくありません
func testActivateWrongStudentNumberMessage(t *testing.T) {
	notFound := newRegisterFixture(t)
	notFound.accounts.provisional = nil

	_, err := notFound.useCase.Execute(context.Background(), activationCommand())
	requireUnprocessable(t, err, wrongStudentCodeMsg)

	mismatch := newRegisterFixture(t)
	mismatch.highSchools.summary.SchoolCode = "XYZ"

	_, err = mismatch.useCase.Execute(context.Background(), activationCommand())
	requireUnprocessable(t, err, wrongStudentCodeMsg)
}

// 有効化で生徒コードの形式が不正なら422
func testActivateInvalidStudentNumber(t *testing.T) {
	f := newRegisterFixture(t)
	cmd := activationCommand()
	cmd.StudentNumber = ptr("abc")

	_, err := f.useCase.Execute(context.Background(), cmd)

	requireUnprocessable(t, err, "生徒コードの形式が正しくありません")

	var fieldErr apperror.FieldErrorer
	if !errors.As(err, &fieldErr) || fieldErr.Fields()[0].Field != "student_number" {
		t.Errorf("Fields() = %v, want student_number", fieldErr)
	}

	if f.accounts.findCalls != 0 {
		t.Errorf("FindByStudentNumber %d回, want 0回", f.accounts.findCalls)
	}
}

// 有効化で氏名が空なら422
func testActivateBlankName(t *testing.T) {
	f := newRegisterFixture(t)

	blankName := activationCommand()
	blankName.Name = ""

	_, err := f.useCase.Execute(context.Background(), blankName)
	requireUnprocessable(t, err, "氏名を入力してください")

	blankKana := activationCommand()
	blankKana.NameKana = ""

	_, err = f.useCase.Execute(context.Background(), blankKana)
	requireUnprocessable(t, err, "氏名カナを入力してください")

	both := activationCommand()
	both.Name, both.NameKana = "", ""

	_, err = f.useCase.Execute(context.Background(), both)
	requireUnprocessable(t, err, "氏名を入力してください", "氏名カナを入力してください")

	if f.accounts.findCalls != 0 {
		t.Errorf("FindByStudentNumber %d回, want 0回", f.accounts.findCalls)
	}
}

// 有効化で高校が未指定ならErrRegistrationRequirementNotMet
func testActivateHighSchoolMissing(t *testing.T) {
	f := newRegisterFixture(t)
	cmd := activationCommand()
	cmd.HighSchoolID = nil

	_, err := f.useCase.Execute(context.Background(), cmd)

	requireDomainError(t, err, domainerrors.ErrRegistrationRequirementNotMet)

	if f.tx.calls != 0 {
		t.Errorf("トランザクション %d回, want 0回", f.tx.calls)
	}
}

// 有効化で高校が実在しないとErrHighSchoolNotFound
func testActivateHighSchoolNotFound(t *testing.T) {
	f := newRegisterFixture(t)
	f.highSchools.found = false

	_, err := f.useCase.Execute(context.Background(), activationCommand())

	requireDomainError(t, err, domainerrors.ErrHighSchoolNotFound)
}

// 有効化でメールアドレス重複ならErrEmailAlreadyTaken
func testActivateEmailTaken(t *testing.T) {
	f := newRegisterFixture(t)
	f.accounts.activateErr = domainerrors.ErrEmailAlreadyTaken

	_, err := f.useCase.Execute(context.Background(), activationCommand())

	requireDomainError(t, err, domainerrors.ErrEmailAlreadyTaken)
}

// 有効化のパスワードのハッシュ化はトランザクションの外で行われる
func testActivateHashesOutsideTx(t *testing.T) {
	f := newRegisterFixture(t)
	hasher := &txAwareHasher{tx: f.tx}
	f = f.withHasher(hasher)

	f.execute(t, activationCommand())

	if hasher.calls != 1 || hasher.calledInTx {
		t.Errorf("ハッシュ化 %d回・トランザクション内=%v, want 1回・外", hasher.calls, hasher.calledInTx)
	}
}

// 永続化の時点で有効化済みならErrProvisionalAccountAlreadyActivated（同時に有効化された場合）
func testActivateRaceAlreadyActivated(t *testing.T) {
	f := newRegisterFixture(t)
	f.accounts.activateErr = domainerrors.ErrProvisionalAccountAlreadyActivated

	_, err := f.useCase.Execute(context.Background(), activationCommand())

	requireDomainError(t, err, domainerrors.ErrProvisionalAccountAlreadyActivated)

	if f.notifier.calls != 0 {
		t.Errorf("通知 %d回, want 0回", f.notifier.calls)
	}
}

// 通知先がnilだとコンストラクタがpanicする
func testNewRegisterUseCaseNilNotifier(t *testing.T) {
	f := newRegisterFixture(t)

	defer func() {
		if recover() == nil {
			t.Error("panic しなかった, want panic")
		}
	}()

	usecase.NewRegisterUseCase(
		f.roles, f.highSchools, f.grades, f.accounts,
		&service.RegistrationEligibilityPolicy{}, &service.ProvisionalAccountActivationPolicy{},
		fakeHasher{}, f.tx, f.assembler, nil,
	)
}

// 有効化に失敗したら通知しない
func testActivateFailureDoesNotNotify(t *testing.T) {
	f := newRegisterFixture(t)
	f.accounts.activateErr = domainerrors.ErrEmailAlreadyTaken

	_, _ = f.useCase.Execute(context.Background(), activationCommand())

	if f.notifier.calls != 0 {
		t.Errorf("通知 %d回, want 0回", f.notifier.calls)
	}
}

// requireWrapped は、err が AppError でなく、cause を含み、永続化も通知もされていないことを確かめます。
func requireWrapped(t *testing.T, name string, err, cause error, f *registerFixture) {
	t.Helper()

	var appErr apperror.AppError
	if errors.As(err, &appErr) || !errors.Is(err, cause) {
		t.Errorf("%s: error = %v, want AppError でなく %v を含む", name, err, cause)
	}

	if f.accounts.createCalls != 0 || f.accounts.activateCalls != 0 || f.notifier.calls != 0 {
		t.Errorf("%s: Create %d回・Activate %d回・通知 %d回, want 0回",
			name, f.accounts.createCalls, f.accounts.activateCalls, f.notifier.calls)
	}
}

// 通常登録の高校・学年・ハッシュ化・トランザクションのエラーは422にせず返す
func testRegisterDependencyErrors(t *testing.T) {
	cause := errors.New("dependency down")
	tests := []struct {
		name  string
		setup func(*registerFixture) *registerFixture
	}{
		{"高校の取得", func(f *registerFixture) *registerFixture { f.highSchools.err = cause; return f }},
		{"学年の確認", func(f *registerFixture) *registerFixture { f.grades.err = cause; return f }},
		{"ハッシュ化", func(f *registerFixture) *registerFixture {
			return f.withHasher(failingHasher{err: cause})
		}},
		{"トランザクション", func(f *registerFixture) *registerFixture { f.tx.err = cause; return f }},
	}

	for _, tt := range tests {
		f := tt.setup(newRegisterFixture(t))

		_, err := f.useCase.Execute(context.Background(), baseCommand(valueobject.RoleNameTeacher))

		requireWrapped(t, tt.name, err, cause, f)
	}
}

// 有効化の検索・高校・ハッシュ化のエラーは422にせず返す
func testActivateDependencyErrors(t *testing.T) {
	cause := errors.New("dependency down")
	tests := []struct {
		name  string
		setup func(*registerFixture) *registerFixture
	}{
		{"仮アカウントの検索", func(f *registerFixture) *registerFixture { f.accounts.findErr = cause; return f }},
		{"高校の取得", func(f *registerFixture) *registerFixture { f.highSchools.err = cause; return f }},
		{"ハッシュ化", func(f *registerFixture) *registerFixture {
			return f.withHasher(failingHasher{err: cause})
		}},
		{"トランザクション", func(f *registerFixture) *registerFixture { f.tx.err = cause; return f }},
	}

	for _, tt := range tests {
		f := tt.setup(newRegisterFixture(t))

		_, err := f.useCase.Execute(context.Background(), activationCommand())

		requireWrapped(t, tt.name, err, cause, f)
	}
}

// Domain Errorの本文が現行のユーザー向けの文言になる
func testRegisterDomainErrorMessages(t *testing.T) {
	duplicate := newRegisterFixture(t)
	duplicate.accounts.createErr = domainerrors.ErrEmailAlreadyTaken

	_, err := duplicate.useCase.Execute(context.Background(), baseCommand(valueobject.RoleNameTeacher))
	requireUnprocessable(t, err, "メールアドレスはすでに存在します")

	_, err = newRegisterFixture(t).useCase.Execute(context.Background(), baseCommand("guardian"))
	requireUnprocessable(t, err, "無効なユーザーロールです")

	activated := newRegisterFixture(t)
	activated.accounts.provisional.PasswordResetRequired = false

	_, err = activated.useCase.Execute(context.Background(), activationCommand())
	requireUnprocessable(t, err, "このアカウントは既に有効化されています")

	noSchool := newRegisterFixture(t)
	noSchool.highSchools.found = false

	_, err = noSchool.useCase.Execute(context.Background(), baseCommand(valueobject.RoleNameTeacher))
	requireUnprocessable(t, err, "学校が見つかりません")

	noGrade := newRegisterFixture(t)
	noGrade.grades.exists = false

	_, err = noGrade.useCase.Execute(context.Background(), baseCommand(valueobject.RoleNameTeacher))
	requireUnprocessable(t, err, "学年が見つかりません")
}

// ロール無し
func testActivateRoleMissing(t *testing.T) {
	f := newRegisterFixture(t)
	f.accounts.provisional.UserRoleID = 0

	_, err := f.useCase.Execute(context.Background(), activationCommand())

	requireUnprocessable(t, err, "生徒コードは入力しないでください", "ロールを入力してください")

	if !errors.Is(err, domainerrors.ErrAccountRoleMissing) {
		t.Errorf("error = %v, want ErrAccountRoleMissing", err)
	}

	if f.accounts.activateCalls != 0 || f.notifier.calls != 0 {
		t.Errorf("Activate %d回・通知 %d回, want 0回・0回", f.accounts.activateCalls, f.notifier.calls)
	}
}
