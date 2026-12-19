package usecase_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

type fakeHighSchools struct {
	summary application.HighSchoolSummary
	found   bool
	err     error
	calls   int
}

func (f *fakeHighSchools) ExistsHighSchool(context.Context, uint) (bool, error) {
	return f.found, f.err
}

func (f *fakeHighSchools) FindHighSchoolByID(
	context.Context, uint,
) (application.HighSchoolSummary, bool, error) {
	f.calls++

	return f.summary, f.found, f.err
}

type fakeGrades struct {
	summary application.GradeSummary
	found   bool
	err     error
	calls   int
}

func (f *fakeGrades) ExistsGradeInHighSchool(context.Context, uint, uint) (bool, error) {
	return f.found, f.err
}

func (f *fakeGrades) FindGradeByID(context.Context, uint) (application.GradeSummary, bool, error) {
	f.calls++

	return f.summary, f.found, f.err
}

type fakeProfiles struct {
	summary application.ProfileSummary
	err     error
	gotID   uint
}

func (f *fakeProfiles) FindProfileSummary(
	_ context.Context, userID uint,
) (application.ProfileSummary, error) {
	f.gotID = userID

	return f.summary, f.err
}

type fakePermissions struct {
	summary *application.TeacherPermissionSummary
	err     error
	calls   int
	gotID   uint
}

func (f *fakePermissions) FindTeacherPermission(
	_ context.Context, teacherID uint,
) (*application.TeacherPermissionSummary, error) {
	f.calls++
	f.gotID = teacherID

	return f.summary, f.err
}

// assemblerFixture は、Assembler とその依存の偽物です。
type assemblerFixture struct {
	highSchools *fakeHighSchools
	grades      *fakeGrades
	profiles    *fakeProfiles
	permissions *fakePermissions
	assembler   *usecase.UserDetailAssembler
}

func newAssemblerFixture() *assemblerFixture {
	f := &assemblerFixture{
		highSchools: &fakeHighSchools{
			summary: application.HighSchoolSummary{
				ID: 10, Name: "第一高校", SchoolCode: "ABC", CSVManaged: true,
			},
			found: true,
		},
		grades: &fakeGrades{
			summary: application.GradeSummary{ID: 20, Year: 1, DisplayName: "1年"}, found: true,
		},
		profiles: &fakeProfiles{summary: application.ProfileSummary{
			Name: "山田太郎", NameKana: "ヤマダタロウ", ProfileCompleted: true,
			PhoneNumber: ptr("09012345678"), Birthday: ptr(time.Date(2008, 4, 1, 0, 0, 0, 0, time.UTC)),
		}},
		permissions: &fakePermissions{
			summary: &application.TeacherPermissionSummary{ID: 30, GradeScope: "own_grade"},
		},
	}
	f.assembler = usecase.NewUserDetailAssembler(f.highSchools, f.grades, f.profiles, f.permissions)

	return f
}

func ptr[T any](v T) *T { return &v }

func newAccount(t *testing.T, mutate func(*entity.NewAccountInput)) *entity.Account {
	t.Helper()

	email, err := valueobject.NewEmail("taro@example.com")
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}

	in := entity.NewAccountInput{ID: 7, Email: email, PasswordHash: "hash", UserRoleID: 2, JTI: "jti"}
	if mutate != nil {
		mutate(&in)
	}

	account, err := entity.NewAccount(in)
	if err != nil {
		t.Fatalf("NewAccount() error = %v", err)
	}

	return account
}

func mustStudentNumber(t *testing.T, raw string) *valueobject.StudentNumber {
	t.Helper()

	sn, err := valueobject.NewStudentNumber(raw)
	if err != nil {
		t.Fatalf("NewStudentNumber() error = %v", err)
	}

	return &sn
}

func TestUserDetailAssembler_Assemble(t *testing.T) {
	t.Run("各Readerの結果が合成される", testAssembleCombinesReaders)
	t.Run("高校・学年が未設定ならDirectoryを呼ばずnilになる", testAssembleSkipsUnsetSchool)
	t.Run("教員のときだけ権限設定を取得し無ければnilになる", testAssembleTeacherPermission)
	t.Run("生徒はStudentNumberの有無でAccountLinkedが決まり生徒以外はnil", testAssembleAccountLinked)
	t.Run("各Directory・Readerのエラーが伝播する", testAssemblePropagatesErrors)
}

// 各Readerの結果が合成される
func testAssembleCombinesReaders(t *testing.T) {
	ctx := context.Background()
	f := newAssemblerFixture()
	account := newAccount(t, func(in *entity.NewAccountInput) {
		in.HighSchoolID, in.GradeID = ptr(uint(10)), ptr(uint(20))
	})

	got, err := f.assembler.Assemble(ctx, account, valueobject.RoleNameTeacher)
	if err != nil {
		t.Fatalf("Assemble() error = %v", err)
	}

	want := dto.UserDetail{
		AccountID: 7, Email: "taro@example.com", RoleID: 2, RoleName: "teacher",
		HighSchool:        &f.highSchools.summary,
		Grade:             &f.grades.summary,
		Profile:           f.profiles.summary,
		TeacherPermission: f.permissions.summary,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Assemble() = %+v, want %+v", got, want)
	}
	if f.profiles.gotID != 7 {
		t.Errorf("FindProfileSummaryに渡したID = %d, want 7", f.profiles.gotID)
	}
}

// 高校・学年が未設定ならDirectoryを呼ばずnilになる
func testAssembleSkipsUnsetSchool(t *testing.T) {
	ctx := context.Background()
	f := newAssemblerFixture()

	got, err := f.assembler.Assemble(ctx, newAccount(t, nil), valueobject.RoleNameAdmin)
	if err != nil {
		t.Fatalf("Assemble() error = %v", err)
	}

	if got.HighSchool != nil || got.Grade != nil {
		t.Errorf("HighSchool = %v, Grade = %v, want nil", got.HighSchool, got.Grade)
	}
	if f.highSchools.calls != 0 || f.grades.calls != 0 {
		t.Errorf("Directoryの呼び出し = 高校%d回・学年%d回, want 0回", f.highSchools.calls, f.grades.calls)
	}
}

// 教員のときだけ権限設定を取得し無ければnilになる
func testAssembleTeacherPermission(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name      string
		role      string
		permit    *application.TeacherPermissionSummary
		wantCalls int
		wantNil   bool
	}{
		{name: "教員で設定があれば返る", role: valueobject.RoleNameTeacher,
			permit: &application.TeacherPermissionSummary{ID: 30}, wantCalls: 1},
		{name: "教員で設定が無ければnil", role: valueobject.RoleNameTeacher, wantCalls: 1, wantNil: true},
		{name: "生徒は取得しない", role: valueobject.RoleNameStudent, wantNil: true},
		{name: "管理者は取得しない", role: valueobject.RoleNameAdmin, wantNil: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAssemblerFixture()
			f.permissions.summary = tt.permit

			got, err := f.assembler.Assemble(ctx, newAccount(t, nil), tt.role)
			if err != nil {
				t.Fatalf("Assemble() error = %v", err)
			}

			if f.permissions.calls != tt.wantCalls {
				t.Errorf("FindTeacherPermissionの呼び出し = %d回, want %d回", f.permissions.calls, tt.wantCalls)
			}
			if (got.TeacherPermission == nil) != tt.wantNil {
				t.Errorf("TeacherPermission = %v, want nil = %v", got.TeacherPermission, tt.wantNil)
			}
			if tt.wantCalls == 1 && f.permissions.gotID != 7 {
				t.Errorf("FindTeacherPermissionに渡したID = %d, want 7", f.permissions.gotID)
			}
		})
	}
}

// 生徒はStudentNumberの有無でAccountLinkedが決まり生徒以外はnil
func testAssembleAccountLinked(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name   string
		role   string
		number *valueobject.StudentNumber
		want   *bool
	}{
		{name: "生徒で生徒コードがあれば真", role: valueobject.RoleNameStudent,
			number: mustStudentNumber(t, "ABC-0001"), want: ptr(true)},
		{name: "生徒で生徒コードが無ければ偽", role: valueobject.RoleNameStudent, want: ptr(false)},
		{name: "教員はnil", role: valueobject.RoleNameTeacher,
			number: mustStudentNumber(t, "ABC-0001")},
		{name: "管理者はnil", role: valueobject.RoleNameAdmin},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAssemblerFixture()
			account := newAccount(t, func(in *entity.NewAccountInput) { in.StudentNumber = tt.number })

			got, err := f.assembler.Assemble(ctx, account, tt.role)
			if err != nil {
				t.Fatalf("Assemble() error = %v", err)
			}

			if !reflect.DeepEqual(got.AccountLinked, tt.want) {
				t.Errorf("AccountLinked = %v, want %v", got.AccountLinked, tt.want)
			}
		})
	}
}

// 各Directory・Readerのエラーが伝播する
func testAssemblePropagatesErrors(t *testing.T) {
	ctx := context.Background()
	errBoom := errors.New("boom")
	tests := []struct {
		name   string
		role   string
		inject func(*assemblerFixture)
	}{
		{name: "高校", role: valueobject.RoleNameStudent,
			inject: func(f *assemblerFixture) { f.highSchools.err = errBoom }},
		{name: "学年", role: valueobject.RoleNameStudent,
			inject: func(f *assemblerFixture) { f.grades.err = errBoom }},
		{name: "プロフィール", role: valueobject.RoleNameStudent,
			inject: func(f *assemblerFixture) { f.profiles.err = errBoom }},
		{name: "教員の権限設定", role: valueobject.RoleNameTeacher,
			inject: func(f *assemblerFixture) { f.permissions.err = errBoom }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newAssemblerFixture()
			tt.inject(f)
			account := newAccount(t, func(in *entity.NewAccountInput) {
				in.HighSchoolID, in.GradeID = ptr(uint(10)), ptr(uint(20))
			})

			_, err := f.assembler.Assemble(ctx, account, tt.role)
			if !errors.Is(err, errBoom) {
				t.Errorf("Assemble() error = %v, want errBoomを含む", err)
			}
		})
	}
}
