package gormrepo_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/domainerror"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/infrastructure/gormrepo"
)

// 役割（user_roles.name の整数）です。
const (
	roleStudent int32 = 1
	roleTeacher int32 = 2
)

// fixture は、テスト専用のトランザクションと、高校2校・役割の行です。
type fixture struct {
	tx     *gorm.DB
	repo   repository.TeacherPermissionRepository
	school uint
	other  uint
	roles  map[int32]uint
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.TeacherPermissions)

	tx := testdb.Begin(t, db)
	f := &fixture{
		tx:    tx,
		repo:  gormrepo.NewTeacherPermissionRepository(tx, roleTeacher),
		roles: map[int32]uint{},
	}

	for _, name := range []int32{0, roleStudent, roleTeacher} {
		f.roles[name] = findOrInsertRole(t, tx, name)
	}

	sfx := testdb.Unique(t)
	prefecture := testdb.Insert(t, tx, testdb.Prefectures, map[string]any{"name": "県" + sfx})
	f.school = testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"name": "高校A" + sfx, "prefecture_id": prefecture, "school_code": "A" + sfx,
	})
	f.other = testdb.Insert(t, tx, testdb.HighSchools, map[string]any{
		"name": "高校B" + sfx, "prefecture_id": prefecture, "school_code": "B" + sfx,
	})

	return f
}

// findOrInsertRole は、user_roles.name が一意なため、既にある行は作り直さずそのIDを返します。
func findOrInsertRole(t *testing.T, tx *gorm.DB, name int32) uint {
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

// user は users に1行を作り、そのIDを返します。values で指定しない列は、同校の教員として補います。
func (f *fixture) user(t *testing.T, values map[string]any) uint {
	t.Helper()

	sfx := testdb.Unique(t)
	row := map[string]any{
		"email": "u" + sfx + "@example.com", "encrypted_password": "hash", "jti": "jti-" + sfx,
		"user_role_id": f.roles[roleTeacher], "high_school_id": f.school,
		"name": "氏名" + sfx, "name_kana": "しめい" + sfx,
	}
	for column, value := range values {
		row[column] = value
	}

	return testdb.Insert(t, f.tx, testdb.Users, row)
}

// permission は teacher_permissions に1行を作り、そのIDを返します。
func (f *fixture) permission(t *testing.T, userID uint, scope int, manage bool, version int) uint {
	t.Helper()

	return testdb.Insert(t, f.tx, testdb.TeacherPermissions, map[string]any{
		"user_id": userID, "grade_scope": scope, "manage_other_teachers": manage,
		"lock_version": version,
	})
}

// row は teacher_permissions の行の、検証する列です。
type row struct {
	GradeScope          int
	ManageOtherTeachers bool
	LockVersion         int
}

func (f *fixture) row(t *testing.T, id uint) row {
	t.Helper()

	var r row
	err := f.tx.Raw(
		"SELECT grade_scope, manage_other_teachers, lock_version"+
			" FROM teacher_permissions WHERE id = ?", id,
	).Scan(&r).Error
	if err != nil {
		t.Fatalf("teacher_permissionsの取得に失敗しました: %v", err)
	}

	return r
}

func ids(records []repository.TeacherPermissionRecord) []uint {
	out := make([]uint, 0, len(records))
	for _, r := range records {
		out = append(out, r.TeacherID)
	}

	return out
}

func equalIDs(got, want []uint) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}

	return true
}

// listAll は、1ページ目を20件で取得します。
func (f *fixture) listAll(t *testing.T) []repository.TeacherPermissionRecord {
	t.Helper()

	got, _, err := f.repo.ListBySchool(context.Background(), f.school, 1, 20)
	if err != nil {
		t.Fatalf("ListBySchool() error = %v", err)
	}

	return got
}

// checkPage は、1ページ1件で page を取得し、教員のIDの並びと総件数2を確かめます。
func (f *fixture) checkPage(t *testing.T, page int, want []uint) {
	t.Helper()

	got, total, err := f.repo.ListBySchool(context.Background(), f.school, page, 1)
	if err != nil {
		t.Fatalf("ListBySchool() error = %v", err)
	}
	if total != 2 || !equalIDs(ids(got), want) {
		t.Errorf("page %d: ids = %v, total = %d, want %v, 2", page, ids(got), total, want)
	}
}

func TestListBySchool(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	// 作成順とname_kana順が逆になるように、権限なしの教員を先に作る
	noPerm := f.user(t, map[string]any{"name": "権限なし", "name_kana": "い"})
	withPerm := f.user(t, map[string]any{"name": "権限あり", "name_kana": "あ"})
	permID := f.permission(t, withPerm, 1, true, 3)
	// 対象外: 無効・生徒・管理者・他校
	for _, v := range []map[string]any{
		{"deleted_at": time.Now().UTC()}, {"user_role_id": f.roles[roleStudent]},
		{"user_role_id": f.roles[0]}, {"high_school_id": f.other},
	} {
		f.user(t, v)
	}

	t.Run("同校の有効な教員だけを返す", func(t *testing.T) {
		got, total, err := f.repo.ListBySchool(ctx, f.school, 1, 20)
		if err != nil {
			t.Fatalf("ListBySchool() error = %v", err)
		}
		if total != 2 || !equalIDs(ids(got), []uint{withPerm, noPerm}) {
			t.Fatalf("ids = %v, total = %d, want [%d %d], 2", ids(got), total, withPerm, noPerm)
		}

		p := got[0].Permission
		if p == nil || p.ID != permID || p.TeacherID != withPerm || p.HighSchoolID != f.school ||
			p.GradeScope.String() != "all_grades" || !p.ManageOtherTeachers.CanManage() ||
			p.LockVersion != 3 {
			t.Errorf("Permission = %+v, want id=%d all_grades true lock_version=3", p, permID)
		}
		if got[0].TeacherName != "権限あり" || got[0].TeacherNameKana != "あ" {
			t.Errorf("name = %q, kana = %q", got[0].TeacherName, got[0].TeacherNameKana)
		}
	})

	t.Run("権限レコードの無い教員も返す", func(t *testing.T) {
		got := f.listAll(t)
		if got[1].TeacherID != noPerm || got[1].Permission != nil || got[1].TeacherName != "権限なし" {
			t.Errorf("record = %+v, want Permission nil for teacher %d", got[1], noPerm)
		}
	})

	t.Run("name_kana昇順", func(t *testing.T) {
		got := f.listAll(t)
		if !equalIDs(ids(got), []uint{withPerm, noPerm}) {
			t.Errorf("ids = %v, want [%d %d]", ids(got), withPerm, noPerm)
		}
	})

	t.Run("ページ境界", func(t *testing.T) {
		f.checkPage(t, 1, []uint{withPerm})
		f.checkPage(t, 2, []uint{noPerm})
		f.checkPage(t, 3, nil)
	})
}

func TestFindByTeacherID(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	teacher := f.user(t, map[string]any{"name": "対象", "name_kana": "たいしょう"})
	permID := f.permission(t, teacher, 0, false, 2)
	noPerm := f.user(t, nil)

	t.Run("同校の教員を返す", func(t *testing.T) {
		got, err := f.repo.FindByTeacherID(ctx, f.school, teacher)
		if err != nil || got == nil {
			t.Fatalf("FindByTeacherID() = %v, %v, want record", got, err)
		}

		p := got.Permission
		if p == nil || p.ID != permID || p.TeacherID != teacher || p.GradeScope.String() != "own_grade" ||
			p.ManageOtherTeachers.CanManage() || p.LockVersion != 2 {
			t.Errorf("Permission = %+v", p)
		}
		if got.TeacherID != teacher || got.TeacherName != "対象" || got.TeacherNameKana != "たいしょう" {
			t.Errorf("record = %+v", got)
		}
	})

	t.Run("権限レコードの無い教員はPermissionがnil", func(t *testing.T) {
		got, err := f.repo.FindByTeacherID(ctx, f.school, noPerm)
		if err != nil || got == nil || got.TeacherID != noPerm || got.Permission != nil {
			t.Errorf("FindByTeacherID() = %+v, %v, want record without Permission", got, err)
		}
	})

	t.Run("他校・無効・不存在はnil", func(t *testing.T) {
		deleted := f.user(t, map[string]any{"deleted_at": time.Now().UTC()})
		student := f.user(t, map[string]any{"user_role_id": f.roles[roleStudent]})
		otherSchool := f.user(t, map[string]any{"high_school_id": f.other})

		for _, id := range []uint{deleted, student, otherSchool, otherSchool + 100000} {
			got, err := f.repo.FindByTeacherID(ctx, f.school, id)
			if err != nil || got != nil {
				t.Errorf("FindByTeacherID(%d) = %+v, %v, want nil, nil", id, got, err)
			}
		}
	})
}

// target は、指定した版・値の TeacherPermission を作ります。
func target(
	t *testing.T, id, teacherID uint, scope string, manage bool, version int,
) *entity.TeacherPermission {
	t.Helper()

	gradeScope, err := valueobject.NewGradeScope(scope)
	if err != nil {
		t.Fatalf("NewGradeScope() error = %v", err)
	}

	p, err := entity.NewTeacherPermission(
		id, teacherID, 0, gradeScope, valueobject.NewManageOtherTeachersFlag(manage),
	)
	if err != nil {
		t.Fatalf("NewTeacherPermission() error = %v", err)
	}
	p.LockVersion = version

	return p
}

func TestUpdate(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	t.Run("版が一致するとき更新されlock_versionが進む", func(t *testing.T) {
		teacher := f.user(t, nil)
		id := f.permission(t, teacher, 0, false, 2)

		p := target(t, id, teacher, "all_grades", true, 2)
		if err := f.repo.Update(ctx, p); err != nil {
			t.Fatalf("Update() error = %v", err)
		}
		if p.LockVersion != 3 {
			t.Errorf("LockVersion = %d, want 3", p.LockVersion)
		}
		if got := f.row(t, id); got != (row{GradeScope: 1, ManageOtherTeachers: true, LockVersion: 3}) {
			t.Errorf("row = %+v, want {1 true 3}", got)
		}
	})

	t.Run("own_gradeとfalseへも更新できる", func(t *testing.T) {
		teacher := f.user(t, nil)
		id := f.permission(t, teacher, 1, true, 0)

		if err := f.repo.Update(ctx, target(t, id, teacher, "own_grade", false, 0)); err != nil {
			t.Fatalf("Update() error = %v", err)
		}
		if got := f.row(t, id); got != (row{GradeScope: 0, ManageOtherTeachers: false, LockVersion: 1}) {
			t.Errorf("row = %+v, want {0 false 1}", got)
		}
	})

	t.Run("版が一致しないときErrOptimisticLockConflict", func(t *testing.T) {
		teacher := f.user(t, nil)
		id := f.permission(t, teacher, 1, true, 5)

		p := target(t, id, teacher, "own_grade", false, 4)
		err := f.repo.Update(ctx, p)
		if !errors.Is(err, domainerror.ErrOptimisticLockConflict) {
			t.Fatalf("Update() error = %v, want ErrOptimisticLockConflict", err)
		}
		if p.LockVersion != 4 {
			t.Errorf("LockVersion = %d, want unchanged 4", p.LockVersion)
		}
		if got := f.row(t, id); got != (row{GradeScope: 1, ManageOtherTeachers: true, LockVersion: 5}) {
			t.Errorf("row = %+v, want unchanged {1 true 5}", got)
		}
	})
}

func TestGradeScopeConversion(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	t.Run("整数と文字列を相互に変換する", func(t *testing.T) {
		tests := []struct {
			column int
			scope  string
		}{{column: 0, scope: "own_grade"}, {column: 1, scope: "all_grades"}}

		for _, tt := range tests {
			teacher := f.user(t, nil)
			id := f.permission(t, teacher, tt.column, true, 0)

			got, err := f.repo.FindByTeacherID(ctx, f.school, teacher)
			if err != nil || got == nil || got.Permission.GradeScope.String() != tt.scope {
				t.Errorf("読み取り: 整数%d = %+v, %v, want %s", tt.column, got, err, tt.scope)
			}

			// 逆向きに、別の値へ更新して列の整数を確かめる
			other := map[int]string{0: "all_grades", 1: "own_grade"}[tt.column]
			if err := f.repo.Update(ctx, target(t, id, teacher, other, true, 0)); err != nil {
				t.Fatalf("Update() error = %v", err)
			}
			if f.row(t, id).GradeScope == tt.column {
				t.Errorf("書き込み: %s の列が %d のまま", other, tt.column)
			}
		}
	})
}

func TestFindGradeScopeByTeacherID(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	t.Run("所属校を問わず取得できる", func(t *testing.T) {
		teacher := f.user(t, map[string]any{"high_school_id": f.other, "deleted_at": time.Now().UTC()})
		f.permission(t, teacher, 1, false, 0)

		got, err := f.repo.FindGradeScopeByTeacherID(ctx, teacher)
		if err != nil || got == nil || got.String() != "all_grades" {
			t.Errorf("FindGradeScopeByTeacherID() = %v, %v, want all_grades", got, err)
		}
	})

	t.Run("権限レコードが無ければnil", func(t *testing.T) {
		got, err := f.repo.FindGradeScopeByTeacherID(ctx, f.user(t, nil))
		if err != nil || got != nil {
			t.Errorf("FindGradeScopeByTeacherID() = %v, %v, want nil, nil", got, err)
		}
	})
}

func TestFindManageOtherTeachersByTeacherID(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	t.Run("所属校を問わず取得できる", func(t *testing.T) {
		yes := f.user(t, map[string]any{"high_school_id": f.other})
		f.permission(t, yes, 0, true, 0)
		no := f.user(t, nil)
		f.permission(t, no, 0, false, 0)

		for id, want := range map[uint]bool{yes: true, no: false} {
			got, err := f.repo.FindManageOtherTeachersByTeacherID(ctx, id)
			if err != nil || got != want {
				t.Errorf("FindManageOtherTeachersByTeacherID(%d) = %v, %v, want %v", id, got, err, want)
			}
		}
	})

	t.Run("権限レコードが無ければfalse", func(t *testing.T) {
		got, err := f.repo.FindManageOtherTeachersByTeacherID(ctx, f.user(t, nil))
		if err != nil || got {
			t.Errorf("FindManageOtherTeachersByTeacherID() = %v, %v, want false, nil", got, err)
		}
	})
}

func TestFindPermissionByTeacherID(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)

	t.Run("id・grade_scope・manage_other_teachersを所属校を問わず取得できる", func(t *testing.T) {
		teacher := f.user(t, map[string]any{"high_school_id": f.other, "deleted_at": time.Now().UTC()})
		id := f.permission(t, teacher, 0, true, 7)

		got, err := f.repo.FindPermissionByTeacherID(ctx, teacher)
		if err != nil || got == nil {
			t.Fatalf("FindPermissionByTeacherID() = %v, %v, want value", got, err)
		}
		if got.ID != id || got.GradeScope.String() != "own_grade" ||
			!got.ManageOtherTeachers.CanManage() {
			t.Errorf("FindPermissionByTeacherID() = %+v, want id=%d own_grade true", got, id)
		}
	})

	t.Run("権限レコードが無ければnil", func(t *testing.T) {
		got, err := f.repo.FindPermissionByTeacherID(ctx, f.user(t, nil))
		if err != nil || got != nil {
			t.Errorf("FindPermissionByTeacherID() = %v, %v, want nil, nil", got, err)
		}
	})
}
