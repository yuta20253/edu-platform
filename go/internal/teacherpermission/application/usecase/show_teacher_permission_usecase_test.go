package usecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

// fakeRepo は、決めた結果を返し、呼び出しを記録する TeacherPermissionRepository の偽物です。
type fakeRepo struct {
	// records は教員のIDごとの記録、schools は教員のIDごとの所属校です。FindByTeacherID は所属校が一致する場合だけ返す。
	records map[uint]repository.TeacherPermissionRecord
	schools map[uint]uint
	refs    map[uint]*repository.PermissionRef

	listRecords []repository.TeacherPermissionRecord
	listTotal   int
	updateErr   error

	gotSchool, gotPerPage, gotPage int
	updated                        []entity.TeacherPermission
}

func (r *fakeRepo) ListBySchool(
	_ context.Context, highSchoolID uint, page, perPage int,
) ([]repository.TeacherPermissionRecord, int, error) {
	r.gotSchool, r.gotPage, r.gotPerPage = int(highSchoolID), page, perPage

	return r.listRecords, r.listTotal, nil
}

func (r *fakeRepo) FindByTeacherID(
	_ context.Context, highSchoolID, teacherID uint,
) (*repository.TeacherPermissionRecord, error) {
	record, ok := r.records[teacherID]
	if !ok || r.schools[teacherID] != highSchoolID {
		return nil, nil
	}

	return &record, nil
}

func (r *fakeRepo) Update(_ context.Context, p *entity.TeacherPermission) error {
	r.updated = append(r.updated, *p)

	if r.updateErr != nil {
		return r.updateErr
	}

	// 実Repositoryと同じく、成功時は引数の版を更新後の値に進める
	p.LockVersion++

	return nil
}

func (r *fakeRepo) FindGradeScopeByTeacherID(
	context.Context, uint,
) (*valueobject.GradeScope, error) {
	return nil, nil
}

func (r *fakeRepo) FindManageOtherTeachersByTeacherID(context.Context, uint) (bool, error) {
	return false, nil
}

func (r *fakeRepo) FindPermissionByTeacherID(
	_ context.Context, teacherID uint,
) (*repository.PermissionRef, error) {
	return r.refs[teacherID], nil
}

// fakeUsers は、決めた属性・人数を返し、呼び出しを記録する UserDirectory の偽物です。
type fakeUsers struct {
	attrs map[uint]application.UserAttributes
	count int

	gotIDs                  []uint
	countCalls              int
	gotCountSchool, gotExcl uint
}

func (u *fakeUsers) GetUserAttributes(
	_ context.Context, ids []uint,
) ([]application.UserAttributes, error) {
	u.gotIDs = ids

	var out []application.UserAttributes
	for _, id := range ids {
		if a, ok := u.attrs[id]; ok {
			out = append(out, a)
		}
	}

	return out, nil
}

func (u *fakeUsers) CountActiveTeachers(_ context.Context, school, exclude uint) (int, error) {
	u.countCalls++
	u.gotCountSchool, u.gotExcl = school, exclude

	return u.count, nil
}

func ptr[T any](v T) *T { return &v }

func mustPermission(
	t *testing.T, id, teacherID uint, scope string, manage bool, version int,
) *entity.TeacherPermission {
	t.Helper()

	gradeScope, err := valueobject.NewGradeScope(scope)
	if err != nil {
		t.Fatalf("NewGradeScope() error = %v", err)
	}

	p, err := entity.NewTeacherPermission(
		id, teacherID, 1, gradeScope, valueobject.NewManageOtherTeachersFlag(manage),
	)
	if err != nil {
		t.Fatalf("NewTeacherPermission() error = %v", err)
	}
	p.LockVersion = version

	return p
}

func statusOf(t *testing.T, err error) int {
	t.Helper()

	var appErr apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %v, want AppError", err)
	}

	return appErr.StatusCode()
}

func TestShowTeacherPermission(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepo{
		records: map[uint]repository.TeacherPermissionRecord{
			20: {
				TeacherID: 20, TeacherName: "山田", TeacherNameKana: "やまだ",
				Permission: mustPermission(t, 5, 20, "all_grades", true, 4),
			},
			21: {TeacherID: 21, TeacherName: "佐藤", TeacherNameKana: "さとう"},
			30: {TeacherID: 30},
		},
		schools: map[uint]uint{20: 1, 21: 1, 30: 2},
	}
	users := &fakeUsers{attrs: map[uint]application.UserAttributes{
		10: {UserID: 10, HighSchoolID: ptr(uint(1))},
		11: {UserID: 11},
	}}
	uc := usecase.NewShowTeacherPermissionUseCase(repo, users)

	show := func(operator, teacher uint) (dto.ShowTeacherPermissionResult, error) {
		return uc.Execute(ctx, dto.ShowTeacherPermissionQuery{
			RequestingTeacher: dto.RequestingTeacher{TeacherID: operator}, TeacherID: teacher,
		})
	}

	t.Run("同校の教員の詳細を返す", func(t *testing.T) {
		got, err := show(10, 20)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		p := got.Permission.Permission
		if got.Permission.TeacherID != 20 || got.Permission.TeacherName != "山田" ||
			p == nil || p.ID != 5 || p.GradeScope != "all_grades" || !p.ManageOtherTeachers ||
			p.LockVersion != 4 {
			t.Errorf("Execute() = %+v", got)
		}
	})

	t.Run("権限レコードの無い教員はPermissionがnil", func(t *testing.T) {
		got, err := show(10, 21)
		if err != nil || got.Permission.TeacherID != 21 || got.Permission.Permission != nil {
			t.Errorf("Execute() = %+v, %v, want Permission nil", got, err)
		}
	})

	t.Run("他校の教員はErrTargetTeacherNotFound", func(t *testing.T) {
		_, err := show(10, 30)
		if !errors.Is(err, usecase.ErrTargetTeacherNotFound) || statusOf(t, err) != http.StatusNotFound {
			t.Errorf("Execute() error = %v, want ErrTargetTeacherNotFound(404)", err)
		}
	})

	t.Run("所属校がnilなら内部エラー", func(t *testing.T) {
		_, err := show(11, 20)
		if statusOf(t, err) != http.StatusInternalServerError {
			t.Errorf("Execute() error = %v, want 500", err)
		}
	})
}
