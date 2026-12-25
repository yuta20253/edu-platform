package usecase_test

import (
	"context"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

// fakeGrades は、決めた学年を返す GradeDirectory の偽物です。
type fakeGrades struct {
	grades map[uint]application.GradeSummary
}

func (g *fakeGrades) FindGradeByID(
	_ context.Context, id uint,
) (application.GradeSummary, bool, error) {
	grade, ok := g.grades[id]

	return grade, ok, nil
}

func TestListTeacherPermissions(t *testing.T) {
	ctx := context.Background()
	school := uint(1)
	repo := &fakeRepo{}
	users := &fakeUsers{attrs: map[uint]application.UserAttributes{
		10: {UserID: 10, Name: "操作者", NameKana: "そうさしゃ", HighSchoolID: &school, GradeID: ptr(uint(7))},
		11: {UserID: 11, Name: "学年なし", HighSchoolID: &school},
		12: {UserID: 12, Name: "学年不明", HighSchoolID: &school, GradeID: ptr(uint(99))},
	}}
	grades := &fakeGrades{grades: map[uint]application.GradeSummary{
		7: {ID: 7, Year: 2, DisplayName: "2年"},
	}}
	uc := usecase.NewListTeacherPermissionsUseCase(repo, users, grades)

	list := func(operator uint, page, perPage int) (dto.ListTeacherPermissionsResult, error) {
		return uc.Execute(ctx, dto.ListTeacherPermissionsQuery{
			RequestingTeacher: dto.RequestingTeacher{TeacherID: operator}, Page: page, PerPage: perPage,
		})
	}

	t.Run("同校の一覧とページ情報を返す", func(t *testing.T) {
		repo.listRecords = []repository.TeacherPermissionRecord{
			{TeacherID: 20, TeacherName: "山田", Permission: mustPermission(t, 5, 20, "own_grade", false, 2)},
			{TeacherID: 21, TeacherName: "佐藤"},
		}
		repo.listTotal = 25

		got, err := list(10, 2, 10)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		if repo.gotSchool != 1 || repo.gotPage != 2 || repo.gotPerPage != 10 {
			t.Errorf("ListBySchool(%d, %d, %d), want (1, 2, 10)", repo.gotSchool, repo.gotPage, repo.gotPerPage)
		}
		if got.CurrentPage != 2 || got.TotalPages != 3 || got.TotalCount != 25 || got.PerPage != 10 {
			t.Errorf("ページ情報 = %+v", got)
		}
		if len(got.Permissions) != 2 || got.Permissions[0].Permission == nil ||
			got.Permissions[0].Permission.LockVersion != 2 || got.Permissions[1].Permission != nil {
			t.Errorf("Permissions = %+v", got.Permissions)
		}
	})

	t.Run("0件なら空一覧を返す", func(t *testing.T) {
		repo.listRecords, repo.listTotal = nil, 0

		got, err := list(10, 1, 20)
		if err != nil || len(got.Permissions) != 0 || got.TotalCount != 0 || got.TotalPages != 1 {
			t.Errorf("Execute() = %+v, %v, want empty with 1 page", got, err)
		}
	})

	t.Run("current_userに氏名・学年・自分の権限が入る", func(t *testing.T) {
		repo.refs = map[uint]*repository.PermissionRef{10: {
			ID: 3, GradeScope: mustScope(t, "all_grades"),
			ManageOtherTeachers: valueobject.NewManageOtherTeachersFlag(true),
		}}

		got, err := list(10, 1, 20)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		cu := got.CurrentUser
		if cu.ID != 10 || cu.Name != "操作者" || cu.NameKana != "そうさしゃ" ||
			cu.Grade == nil || *cu.Grade != (application.GradeSummary{ID: 7, Year: 2, DisplayName: "2年"}) ||
			cu.Permission == nil || cu.Permission.ID != 3 || cu.Permission.GradeScope != "all_grades" ||
			!cu.Permission.ManageOtherTeachers {
			t.Errorf("CurrentUser = %+v", cu)
		}
	})

	t.Run("学年が無い・見つからない場合はGradeがnil、権限レコードが無ければPermissionがnil", func(t *testing.T) {
		for _, operator := range []uint{11, 12} {
			got, err := list(operator, 1, 20)
			if err != nil || got.CurrentUser.Grade != nil || got.CurrentUser.Permission != nil {
				t.Errorf("operator %d: CurrentUser = %+v, %v, want nil Grade・Permission",
					operator, got.CurrentUser, err)
			}
		}
	})

	t.Run("所属校がnilなら内部エラー", func(t *testing.T) {
		users.attrs[13] = application.UserAttributes{UserID: 13}

		_, err := list(13, 1, 20)
		if statusOf(t, err) != 500 {
			t.Errorf("Execute() error = %v, want 500", err)
		}
	})
}

func mustScope(t *testing.T, raw string) valueobject.GradeScope {
	t.Helper()

	scope, err := valueobject.NewGradeScope(raw)
	if err != nil {
		t.Fatalf("NewGradeScope() error = %v", err)
	}

	return scope
}
