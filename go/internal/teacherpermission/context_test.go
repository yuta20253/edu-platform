package teacherpermission_test

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission"
	"github.com/yuta20253/edu-platform/go/internal/user"
)

const roleTeacher int32 = 2

// fixture は、実DB（テスト専用のトランザクション）で組んだ Context と、教員の行です。
type fixture struct {
	tx     *gorm.DB
	tpc    *teacherpermission.Context
	school uint
	grade  uint
	role   uint
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.TeacherPermissions)
	tx := testdb.Begin(t, db)

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	f := &fixture{
		tx: tx,
		tpc: teacherpermission.NewContext(
			tx, user.NewContext(tx, logger, nil, nil, ""), masterdata.NewContext(tx, logger),
		),
	}

	var roles []uint
	err := tx.Raw("SELECT id FROM user_roles WHERE name = ?", roleTeacher).Scan(&roles).Error
	if err != nil {
		t.Fatalf("ロールの検索に失敗しました: %v", err)
	}
	if len(roles) > 0 {
		f.role = roles[0]
	} else {
		f.role = testdb.Insert(t, tx, testdb.UserRoles, map[string]any{"name": roleTeacher})
	}

	sfx := testdb.Unique(t)
	prefecture := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + sfx})
	f.school = testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"name": "高校" + sfx, "prefecture_id": prefecture, "school_code": "S" + sfx,
	})
	f.grade = testdb.Insert(t, tx, testdb.Grades, map[string]any{
		"high_school_id": f.school, "year": 2,
	})

	return f
}

// teacher は、教員を作ります。scope が負なら権限レコードを作りません。
func (f *fixture) teacher(t *testing.T, scope int, manage bool) (userID, permissionID uint) {
	t.Helper()

	sfx := testdb.Unique(t)
	userID = testdb.Insert(t, f.tx, testdb.Users, map[string]any{
		"email": "u" + sfx + "@example.com", "encrypted_password": "hash", "jti": "jti-" + sfx,
		"user_role_id": f.role, "high_school_id": f.school, "grade_id": f.grade,
	})
	if scope < 0 {
		return userID, 0
	}

	permissionID = testdb.Insert(t, f.tx, testdb.TeacherPermissions, map[string]any{
		"user_id": userID, "grade_scope": scope, "manage_other_teachers": manage,
	})

	return userID, permissionID
}

func TestFindTeacherPermission(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	t.Run("own_gradeの権限を返す", func(t *testing.T) {
		userID, id := f.teacher(t, 0, true)

		got, err := f.tpc.FindTeacherPermission(ctx, userID)
		want := teacherpermission.TeacherPermissionView{
			ID: id, GradeScope: "own_grade", ManageOtherTeachers: true,
		}
		if err != nil || got == nil || *got != want {
			t.Errorf("FindTeacherPermission() = %+v, %v, want %+v", got, err, want)
		}
	})

	t.Run("all_gradesの権限を返す", func(t *testing.T) {
		userID, id := f.teacher(t, 1, false)

		got, err := f.tpc.FindTeacherPermission(ctx, userID)
		want := teacherpermission.TeacherPermissionView{ID: id, GradeScope: "all_grades"}
		if err != nil || got == nil || *got != want {
			t.Errorf("FindTeacherPermission() = %+v, %v, want %+v", got, err, want)
		}
	})

	t.Run("レコードが無ければnilを返す", func(t *testing.T) {
		userID, _ := f.teacher(t, -1, false)

		got, err := f.tpc.FindTeacherPermission(ctx, userID)
		if err != nil || got != nil {
			t.Errorf("FindTeacherPermission() = %+v, %v, want nil, nil", got, err)
		}
	})
}

func TestHasManageOtherTeachersPermission(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	t.Run("trueとfalse", func(t *testing.T) {
		for _, manage := range []bool{true, false} {
			userID, _ := f.teacher(t, 1, manage)

			got, err := f.tpc.HasManageOtherTeachersPermission(ctx, userID)
			if err != nil || got != manage {
				t.Errorf("HasManageOtherTeachersPermission() = %v, %v, want %v", got, err, manage)
			}
		}
	})

	t.Run("レコードが無ければfalse", func(t *testing.T) {
		userID, _ := f.teacher(t, -1, false)

		got, err := f.tpc.HasManageOtherTeachersPermission(ctx, userID)
		if err != nil || got {
			t.Errorf("HasManageOtherTeachersPermission() = %v, %v, want false, nil", got, err)
		}
	})
}

func TestFindGradeRestriction(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	t.Run("own_gradeなら担当学年を返す", func(t *testing.T) {
		userID, _ := f.teacher(t, 0, false)

		got, err := f.tpc.FindGradeRestriction(ctx, userID)
		if err != nil || got == nil || *got != f.grade {
			t.Errorf("FindGradeRestriction() = %v, %v, want %d", got, err, f.grade)
		}
	})

	t.Run("all_gradesならnil", func(t *testing.T) {
		userID, _ := f.teacher(t, 1, false)

		got, err := f.tpc.FindGradeRestriction(ctx, userID)
		if err != nil || got != nil {
			t.Errorf("FindGradeRestriction() = %v, %v, want nil, nil", got, err)
		}
	})

	t.Run("レコードが無ければnil", func(t *testing.T) {
		userID, _ := f.teacher(t, -1, false)

		got, err := f.tpc.FindGradeRestriction(ctx, userID)
		if err != nil || got != nil {
			t.Errorf("FindGradeRestriction() = %v, %v, want nil, nil", got, err)
		}
	})
}
