package contextadapter_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/user"
)

// fakeUserFinder は、user Context へ渡された引数を記録し、決めた結果を返す偽物です。
type fakeUserFinder struct {
	attrs  []user.UserAttributes
	counts []user.CountResult
	err    error

	gotIDs  []uint
	gotCond user.SearchCondition
	gotUnit user.AggregateUnit
}

func (f *fakeUserFinder) GetUserAttributes(
	_ context.Context, ids []uint,
) ([]user.UserAttributes, error) {
	f.gotIDs = ids

	return f.attrs, f.err
}

func (f *fakeUserFinder) CountUsers(
	_ context.Context, cond user.SearchCondition, unit user.AggregateUnit,
) ([]user.CountResult, error) {
	f.gotCond = cond
	f.gotUnit = unit

	return f.counts, f.err
}

func TestGetUserAttributes(t *testing.T) {
	t.Run("本書の型へ変換する", func(t *testing.T) {
		school, grade := uint(3), uint(7)
		finder := &fakeUserFinder{attrs: []user.UserAttributes{{
			ID: 5, Name: "山田", NameKana: "やまだ", Role: user.RoleTeacher,
			HighSchoolID: &school, GradeID: &grade, Deactivated: true,
		}, {ID: 6, Role: user.RoleStudent}}}

		got, err := contextadapter.NewUserDirectory(finder).GetUserAttributes(
			context.Background(), []uint{5, 6},
		)
		if err != nil {
			t.Fatalf("GetUserAttributes() error = %v", err)
		}

		want := []application.UserAttributes{
			{
				UserID: 5, Name: "山田", NameKana: "やまだ", HighSchoolID: &school,
				Role: "teacher", Deactivated: true, GradeID: &grade,
			},
			{UserID: 6, Role: "student"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("GetUserAttributes() = %+v, want %+v", got, want)
		}
		if !reflect.DeepEqual(finder.gotIDs, []uint{5, 6}) {
			t.Errorf("渡したID = %v, want [5 6]", finder.gotIDs)
		}
	})

	t.Run("user Contextのエラーを返す", func(t *testing.T) {
		boom := errors.New("boom")
		finder := &fakeUserFinder{err: boom}

		_, err := contextadapter.NewUserDirectory(finder).GetUserAttributes(
			context.Background(), []uint{1},
		)
		if !errors.Is(err, boom) {
			t.Errorf("GetUserAttributes() error = %v, want boom", err)
		}
	})
}

func TestCountActiveTeachers(t *testing.T) {
	ctx := context.Background()

	t.Run("他の有効教員がいれば1以上", func(t *testing.T) {
		finder := &fakeUserFinder{counts: []user.CountResult{{Count: 2}}}

		got, err := contextadapter.NewUserDirectory(finder).CountActiveTeachers(ctx, 3, 9)
		if err != nil || got != 2 {
			t.Fatalf("CountActiveTeachers() = %d, %v, want 2, nil", got, err)
		}

		want := user.SearchCondition{
			Roles: []user.Role{user.RoleTeacher}, HighSchoolIDs: []uint{3},
			ExcludeIDs: []uint{9}, Deactivated: user.ActiveOnly,
		}
		if !reflect.DeepEqual(finder.gotCond, want) || finder.gotUnit != user.AggregateNone {
			t.Errorf("cond = %+v, unit = %v, want %+v, AggregateNone", finder.gotCond, finder.gotUnit, want)
		}
	})

	t.Run("最後の教員なら0", func(t *testing.T) {
		for _, counts := range [][]user.CountResult{{{Count: 0}}, nil} {
			finder := &fakeUserFinder{counts: counts}

			got, err := contextadapter.NewUserDirectory(finder).CountActiveTeachers(ctx, 3, 9)
			if err != nil || got != 0 {
				t.Errorf("CountActiveTeachers() = %d, %v, want 0, nil", got, err)
			}
		}
	})
}
