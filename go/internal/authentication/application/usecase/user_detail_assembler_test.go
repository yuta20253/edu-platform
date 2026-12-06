package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
)

// assemblerCalls は各依存の呼び出し回数です。
type assemblerCalls struct{ hs, grade, profile, teacher int }

// assemblerCase は UserDetailAssembler の1ケースです。依存のフェイクは既定の空の値で始まります。
type assemblerCase struct {
	name      string
	roleName  string
	opts      []accountOption
	hsDir     *fakeHighSchoolDirectory
	gradeDir  *fakeGradeDirectory
	profile   *fakeProfileReader
	teacher   *fakeTeacherPermissionReader
	check     func(t *testing.T, got dto.UserDetail)
	wantErr   error
	wantCalls assemblerCalls
}

func newAssemblerCase(name, roleName string) assemblerCase {
	return assemblerCase{
		name: name, roleName: roleName,
		hsDir: &fakeHighSchoolDirectory{}, gradeDir: &fakeGradeDirectory{},
		profile: &fakeProfileReader{}, teacher: &fakeTeacherPermissionReader{},
		wantCalls: assemblerCalls{profile: 1},
	}
}

func withSchool(a *entity.Account) {
	a.HighSchoolID = uintPtr(10)
	a.GradeID = uintPtr(20)
}

func accountLinkedCases(t *testing.T) []assemblerCase {
	linked := func(want bool) func(*testing.T, dto.UserDetail) {
		return func(t *testing.T, got dto.UserDetail) {
			if got.AccountLinked == nil || *got.AccountLinked != want {
				t.Errorf("AccountLinked = %v, want %v", got.AccountLinked, want)
			}
		}
	}
	withNumber := func(a *entity.Account) { a.StudentNumber = mustStudentNumber(t, "ABC-123") }

	studentLinked := newAssemblerCase("生徒でStudentNumberがあればAccountLinkedが真", "student")
	studentLinked.opts = []accountOption{withNumber}
	studentLinked.check = linked(true)

	studentUnlinked := newAssemblerCase("生徒でStudentNumberが無ければAccountLinkedが偽", "student")
	studentUnlinked.check = linked(false)

	admin := newAssemblerCase("生徒以外はAccountLinkedがnil", "admin")
	admin.opts = []accountOption{withNumber}
	admin.check = func(t *testing.T, got dto.UserDetail) {
		if got.AccountLinked != nil {
			t.Errorf("AccountLinked = %v, want nil", got.AccountLinked)
		}
	}

	return []assemblerCase{studentLinked, studentUnlinked, admin}
}

func lookupCases(t *testing.T) []assemblerCase {
	perm := &authentication.TeacherPermissionSummary{ID: 3, GradeScope: "all_grades"}
	hs := authentication.HighSchoolSummary{ID: 10, Name: "A高校", SchoolCode: "ABC", CSVManaged: true}
	grade := authentication.GradeSummary{ID: 20, Year: 1, DisplayName: "1年"}
	profile := authentication.ProfileSummary{Name: "山田", NameKana: "ヤマダ", ProfileCompleted: true}

	teacherPerm := newAssemblerCase("教員のみTeacherPermissionReaderが呼ばれ設定が返る", "teacher")
	teacherPerm.teacher.summary = perm
	teacherPerm.wantCalls = assemblerCalls{profile: 1, teacher: 1}
	teacherPerm.check = func(t *testing.T, got dto.UserDetail) {
		if got.TeacherPermission != perm {
			t.Errorf("TeacherPermission = %v, want %v", got.TeacherPermission, perm)
		}
	}

	teacherNone := newAssemblerCase("教員で設定が無ければTeacherPermissionがnil", "teacher")
	teacherNone.wantCalls = assemblerCalls{profile: 1, teacher: 1}
	teacherNone.check = func(t *testing.T, got dto.UserDetail) {
		if got.TeacherPermission != nil {
			t.Errorf("TeacherPermission = %v, want nil", got.TeacherPermission)
		}
	}

	schoolSet := newAssemblerCase("高校・学年が設定されていればDirectoryから取得して設定する", "student")
	schoolSet.opts = []accountOption{withSchool}
	schoolSet.hsDir.summary, schoolSet.hsDir.found = hs, true
	schoolSet.gradeDir.summary, schoolSet.gradeDir.found = grade, true
	schoolSet.profile.summary = profile
	schoolSet.wantCalls = assemblerCalls{hs: 1, grade: 1, profile: 1}
	schoolSet.check = func(t *testing.T, got dto.UserDetail) {
		if got.HighSchool == nil || *got.HighSchool != hs || got.Grade == nil || *got.Grade != grade {
			t.Errorf("HighSchool = %v, Grade = %v", got.HighSchool, got.Grade)
		}

		if got.Profile != profile || got.AccountID != 1 || got.RoleName != "student" ||
			got.RoleID != 1 || got.Email != "user@example.com" {
			t.Errorf("got = %+v", got)
		}
	}

	return []assemblerCase{teacherPerm, teacherNone, schoolSet}
}

func notFoundCases(t *testing.T) []assemblerCase {
	noSchool := newAssemblerCase("高校・学年が未設定ならDirectoryを呼ばずnil", "admin")
	noSchool.check = func(t *testing.T, got dto.UserDetail) {
		if got.HighSchool != nil || got.Grade != nil {
			t.Errorf("HighSchool = %v, Grade = %v, want nil", got.HighSchool, got.Grade)
		}
	}

	notFound := newAssemblerCase("Directoryに該当が無ければnil", "student")
	notFound.opts = []accountOption{withSchool}
	notFound.wantCalls = assemblerCalls{hs: 1, grade: 1, profile: 1}
	notFound.check = noSchool.check

	return []assemblerCase{noSchool, notFound}
}

func errorCases(t *testing.T) []assemblerCase {
	boom := errors.New("boom")

	hsErr := newAssemblerCase("HighSchoolDirectoryのエラーが伝播する", "student")
	hsErr.opts = []accountOption{withSchool}
	hsErr.hsDir.err, hsErr.wantErr = boom, boom
	hsErr.wantCalls = assemblerCalls{hs: 1}

	gradeErr := newAssemblerCase("GradeDirectoryのエラーが伝播する", "student")
	gradeErr.opts = []accountOption{withSchool}
	gradeErr.hsDir.found = true
	gradeErr.gradeDir.err, gradeErr.wantErr = boom, boom
	gradeErr.wantCalls = assemblerCalls{hs: 1, grade: 1}

	profileErr := newAssemblerCase("ProfileReaderのエラーが伝播する", "student")
	profileErr.profile.err, profileErr.wantErr = boom, boom

	teacherErr := newAssemblerCase("TeacherPermissionReaderのエラーが伝播する", "teacher")
	teacherErr.teacher.err, teacherErr.wantErr = boom, boom
	teacherErr.wantCalls = assemblerCalls{profile: 1, teacher: 1}

	return []assemblerCase{hsErr, gradeErr, profileErr, teacherErr}
}

func TestUserDetailAssembler_Assemble(t *testing.T) {
	var cases []assemblerCase

	cases = append(cases, accountLinkedCases(t)...)
	cases = append(cases, lookupCases(t)...)
	cases = append(cases, notFoundCases(t)...)
	cases = append(cases, errorCases(t)...)

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			a := usecase.NewUserDetailAssembler(tt.hsDir, tt.gradeDir, tt.profile, tt.teacher)

			got, err := a.Assemble(context.Background(), newAccount(t, 1, 1, tt.opts...), tt.roleName)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Assemble() error = %v, want %v", err, tt.wantErr)
			}

			calls := assemblerCalls{len(tt.hsDir.calls), len(tt.gradeDir.calls), len(tt.profile.calls),
				len(tt.teacher.calls)}
			if calls != tt.wantCalls {
				t.Errorf("calls = %+v, want %+v", calls, tt.wantCalls)
			}

			if err == nil && tt.check != nil {
				tt.check(t, got)
			}
		})
	}
}
