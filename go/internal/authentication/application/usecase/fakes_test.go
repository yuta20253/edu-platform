package usecase_test

import (
	"context"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
)

// UseCaseのテストで共有する手書きのフェイクです。

type fakeHighSchoolDirectory struct {
	summary application.HighSchoolSummary
	found   bool
	exists  bool
	err     error
	calls   []uint
}

func (f *fakeHighSchoolDirectory) ExistsHighSchool(_ context.Context, id uint) (bool, error) {
	f.calls = append(f.calls, id)

	return f.exists, f.err
}

func (f *fakeHighSchoolDirectory) FindHighSchoolByID(
	_ context.Context,
	id uint,
) (application.HighSchoolSummary, bool, error) {
	f.calls = append(f.calls, id)

	return f.summary, f.found, f.err
}

type fakeGradeDirectory struct {
	summary application.GradeSummary
	found   bool
	exists  bool
	err     error
	calls   []uint
	// existsArgs は ExistsGradeInHighSchool に渡された (highSchoolID, gradeID) です。
	existsArgs [][2]uint
}

func (f *fakeGradeDirectory) ExistsGradeInHighSchool(
	_ context.Context,
	highSchoolID, gradeID uint,
) (bool, error) {
	f.existsArgs = append(f.existsArgs, [2]uint{highSchoolID, gradeID})

	return f.exists, f.err
}

func (f *fakeGradeDirectory) FindGradeByID(
	_ context.Context,
	id uint,
) (application.GradeSummary, bool, error) {
	f.calls = append(f.calls, id)

	return f.summary, f.found, f.err
}

type fakeProfileReader struct {
	summary application.ProfileSummary
	err     error
	calls   []uint
}

func (f *fakeProfileReader) FindProfileSummary(
	_ context.Context,
	userID uint,
) (application.ProfileSummary, error) {
	f.calls = append(f.calls, userID)

	return f.summary, f.err
}

type fakeTeacherPermissionReader struct {
	summary *application.TeacherPermissionSummary
	err     error
	calls   []uint
}

func (f *fakeTeacherPermissionReader) FindTeacherPermission(
	_ context.Context,
	teacherID uint,
) (*application.TeacherPermissionSummary, error) {
	f.calls = append(f.calls, teacherID)

	return f.summary, f.err
}

func mustEmail(t *testing.T, raw string) valueobject.Email {
	t.Helper()

	email, err := valueobject.NewEmail(raw)
	if err != nil {
		t.Fatalf("NewEmail() error = %v", err)
	}

	return email
}

func mustStudentNumber(t *testing.T, raw string) *valueobject.StudentNumber {
	t.Helper()

	sn, err := valueobject.NewStudentNumber(raw)
	if err != nil {
		t.Fatalf("NewStudentNumber() error = %v", err)
	}

	return &sn
}

// accountOption は newAccount で生成したAccountを書き換えます。
type accountOption func(*entity.Account)

func newAccount(t *testing.T, id, roleID uint, opts ...accountOption) *entity.Account {
	t.Helper()

	a, err := entity.NewAccount(entity.NewAccountInput{
		ID: id, Email: mustEmail(t, "user@example.com"), PasswordHash: "hash",
		UserRoleID: roleID, JTI: "jti-current",
	})
	if err != nil {
		t.Fatalf("NewAccount() error = %v", err)
	}

	for _, opt := range opts {
		opt(a)
	}

	return a
}

func uintPtr(v uint) *uint { return &v }
