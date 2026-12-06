package usecase_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/dto"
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
