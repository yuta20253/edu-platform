package usecase_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/domainerror"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/usecase"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/service"
)

// fakeTx は、fn をそのまま実行し、実行した回数を数える TransactionManager の偽物です。
type fakeTx struct{ calls int }

func (m *fakeTx) WithinTransaction(ctx context.Context, fn func(context.Context) error) error {
	m.calls++

	return fn(ctx)
}

// 更新のテストで使う教員のIDです。所属校はすべて1（他校の教員だけ2）です。
const (
	operatorID     = 10 // manage_other_teachers を持つ操作者
	noPermissionOp = 11 // 権限レコードが無い操作者
	deniedOp       = 12 // manage_other_teachers を持たない操作者
	targetID       = 20 // 権限レコードのある更新対象
	noRecordTarget = 21 // 権限レコードが無い更新対象
	otherSchoolID  = 30 // 他校の教員
	targetVersion  = 4
)

type updateEnv struct {
	repo  *fakeRepo
	users *fakeUsers
	tx    *fakeTx
	uc    *usecase.UpdateTeacherPermissionUseCase
}

func newUpdateEnv(t *testing.T) *updateEnv {
	t.Helper()

	school := uint(1)
	repo := &fakeRepo{
		records: map[uint]repository.TeacherPermissionRecord{
			operatorID: {
				TeacherID: operatorID, Permission: mustPermission(t, 50, operatorID, "all_grades", true, 1),
			},
			noPermissionOp: {TeacherID: noPermissionOp},
			deniedOp: {
				TeacherID: deniedOp, Permission: mustPermission(t, 52, deniedOp, "all_grades", false, 1),
			},
			targetID: {
				TeacherID: targetID, TeacherName: "対象", TeacherNameKana: "たいしょう",
				Permission: mustPermission(t, 5, targetID, "all_grades", true, targetVersion),
			},
			noRecordTarget: {TeacherID: noRecordTarget},
			otherSchoolID: {
				TeacherID: otherSchoolID, Permission: mustPermission(t, 9, otherSchoolID, "own_grade", true, 0),
			},
		},
		schools: map[uint]uint{
			operatorID: 1, noPermissionOp: 1, deniedOp: 1, targetID: 1, noRecordTarget: 1, otherSchoolID: 2,
		},
	}

	attrs := map[uint]application.UserAttributes{}
	for _, id := range []uint{operatorID, noPermissionOp, deniedOp, targetID, noRecordTarget} {
		attrs[id] = application.UserAttributes{UserID: id, Role: "teacher", HighSchoolID: &school}
	}
	attrs[99] = application.UserAttributes{UserID: 99, Role: "teacher"}
	attrs[otherSchoolID] = application.UserAttributes{
		UserID: otherSchoolID, Role: "teacher", HighSchoolID: ptr(uint(2)),
	}

	users := &fakeUsers{attrs: attrs, count: 1}
	tx := &fakeTx{}

	return &updateEnv{
		repo: repo, users: users, tx: tx,
		uc: usecase.NewUpdateTeacherPermissionUseCase(
			repo, users, &service.TeacherPermissionUpdateGuard{}, tx,
		),
	}
}

func teacherOp(id uint) dto.Operator {
	return dto.Operator{Kind: dto.OperatorKindTeacher, UserID: id}
}

func (e *updateEnv) exec(
	op dto.Operator, target uint, scope string, version *int,
) (dto.UpdateTeacherPermissionResult, error) {
	return e.uc.Execute(context.Background(), dto.UpdateTeacherPermissionCommand{
		Operator: op, TeacherID: target, GradeScope: scope,
		ManageOtherTeachers: false, LockVersion: version,
	})
}

func (e *updateEnv) wantNoUpdate(t *testing.T, err, want error) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Errorf("Execute() error = %v, want %v", err, want)
	}
	if len(e.repo.updated) != 0 {
		t.Errorf("Update が %d 回呼ばれた, want 0", len(e.repo.updated))
	}
}

func TestUpdateTeacherPermission(t *testing.T) {
	version := ptr(targetVersion)

	t.Run("入力のLockVersionがUpdateへ渡る", func(t *testing.T) {
		e := newUpdateEnv(t)

		if _, err := e.exec(teacherOp(operatorID), targetID, "own_grade", ptr(2)); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		if len(e.repo.updated) != 1 {
			t.Fatalf("Update の呼び出し = %d 回, want 1", len(e.repo.updated))
		}
		got := e.repo.updated[0]
		// 取得した版（4）ではなく、入力の版（2）が渡る
		if got.LockVersion != 2 || got.GradeScope.String() != "own_grade" ||
			got.ManageOtherTeachers.CanManage() {
			t.Errorf("Update に渡した値 = %+v, want lock_version=2 own_grade false", got)
		}
		if e.tx.calls != 1 {
			t.Errorf("WithinTransaction = %d 回, want 1", e.tx.calls)
		}
	})

	t.Run("結果のLockVersionは入力+1", func(t *testing.T) {
		e := newUpdateEnv(t)

		got, err := e.exec(teacherOp(operatorID), targetID, "own_grade", version)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		p := got.Permission.Permission
		if got.Permission.TeacherID != targetID || got.Permission.TeacherName != "対象" ||
			p == nil || p.ID != 5 || p.LockVersion != targetVersion+1 || p.GradeScope != "own_grade" ||
			p.ManageOtherTeachers {
			t.Errorf("Execute() = %+v, want lock_version=%d own_grade false", got, targetVersion+1)
		}
	})

	t.Run("不正なgrade_scopeはErrInvalidGradeScope", func(t *testing.T) {
		e := newUpdateEnv(t)

		_, err := e.exec(teacherOp(operatorID), targetID, "invalid", version)
		e.wantNoUpdate(t, err, domainerrors.ErrInvalidGradeScope)
		if statusOf(t, err) != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", statusOf(t, err))
		}
	})
}

func TestUpdateTeacherPermission_scope(t *testing.T) {
	version := ptr(targetVersion)

	t.Run("操作者の所属校で対象を探す", func(t *testing.T) {
		e := newUpdateEnv(t)

		if _, err := e.exec(teacherOp(operatorID), targetID, "own_grade", version); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if len(e.users.gotIDs) != 1 || e.users.gotIDs[0] != operatorID {
			t.Errorf("GetUserAttributes の引数 = %v, want [%d]", e.users.gotIDs, operatorID)
		}
	})

	t.Run("所属校がnilなら内部エラー", func(t *testing.T) {
		e := newUpdateEnv(t)

		_, err := e.exec(teacherOp(99), targetID, "own_grade", version)
		if statusOf(t, err) != http.StatusInternalServerError || len(e.repo.updated) != 0 {
			t.Errorf("Execute() error = %v, want 500 without Update", err)
		}
	})

	t.Run("対象が他校ならErrTargetTeacherNotFound", func(t *testing.T) {
		e := newUpdateEnv(t)

		_, err := e.exec(teacherOp(operatorID), otherSchoolID, "own_grade", version)
		e.wantNoUpdate(t, err, usecase.ErrTargetTeacherNotFound)
	})

	t.Run("権限レコードの無い対象はErrTargetTeacherNotFound", func(t *testing.T) {
		e := newUpdateEnv(t)

		_, err := e.exec(teacherOp(operatorID), noRecordTarget, "own_grade", version)
		e.wantNoUpdate(t, err, usecase.ErrTargetTeacherNotFound)
	})
}

func TestUpdateTeacherPermission_order(t *testing.T) {
	version := ptr(targetVersion)

	t.Run("権限が無ければErrPermissionDeniedでUpdateしない", func(t *testing.T) {
		for _, op := range []uint{noPermissionOp, deniedOp} {
			e := newUpdateEnv(t)

			_, err := e.exec(teacherOp(op), targetID, "own_grade", version)
			e.wantNoUpdate(t, err, domainerrors.ErrPermissionDenied)
			if statusOf(t, err) != http.StatusForbidden {
				t.Errorf("status = %d, want 403", statusOf(t, err))
			}
		}
	})

	t.Run("LockVersionがnilならErrLockVersionRequired", func(t *testing.T) {
		e := newUpdateEnv(t)

		_, err := e.exec(teacherOp(operatorID), targetID, "own_grade", nil)
		e.wantNoUpdate(t, err, usecase.ErrLockVersionRequired)
		if statusOf(t, err) != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", statusOf(t, err))
		}
	})

	t.Run("権限判定が先で次にLockVersion", func(t *testing.T) {
		e := newUpdateEnv(t)

		// 権限が無ければ、LockVersion が nil でも権限不足が先に返る
		_, err := e.exec(teacherOp(deniedOp), targetID, "own_grade", nil)
		e.wantNoUpdate(t, err, domainerrors.ErrPermissionDenied)

		// 自己更新でも、LockVersion が nil なら LockVersion の不足が先に返る
		_, err = e.exec(teacherOp(operatorID), operatorID, "own_grade", nil)
		e.wantNoUpdate(t, err, usecase.ErrLockVersionRequired)
	})
}

func TestUpdateTeacherPermission_protect(t *testing.T) {
	version := ptr(targetVersion)

	t.Run("自己更新ならErrSelfUpdateNotAllowed", func(t *testing.T) {
		e := newUpdateEnv(t)

		_, err := e.exec(teacherOp(operatorID), operatorID, "own_grade", version)
		e.wantNoUpdate(t, err, domainerrors.ErrSelfUpdateNotAllowed)
		if statusOf(t, err) != http.StatusUnprocessableEntity {
			t.Errorf("status = %d, want 422", statusOf(t, err))
		}
	})

	t.Run("最後の有効教員ならErrLastActiveTeacherProtected", func(t *testing.T) {
		e := newUpdateEnv(t)
		e.users.count = 0

		_, err := e.exec(teacherOp(operatorID), targetID, "own_grade", version)
		e.wantNoUpdate(t, err, domainerrors.ErrLastActiveTeacherProtected)
		if e.users.gotCountSchool != 1 || e.users.gotExcl != targetID {
			t.Errorf("CountActiveTeachers(%d, %d), want (1, %d)",
				e.users.gotCountSchool, e.users.gotExcl, targetID)
		}
	})

	t.Run("管理者は保護ルールを適用しない", func(t *testing.T) {
		e := newUpdateEnv(t)
		e.users.count = 0
		admin := dto.Operator{Kind: dto.OperatorKindAdmin, UserID: 1}

		if _, err := e.exec(admin, targetID, "own_grade", version); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		// 対象の所属校を user Context から取得し、他教員数は数えない
		if len(e.users.gotIDs) != 1 || e.users.gotIDs[0] != targetID || e.users.countCalls != 0 {
			t.Errorf("GetUserAttributes = %v, CountActiveTeachers = %d回", e.users.gotIDs, e.users.countCalls)
		}
		if len(e.repo.updated) != 1 {
			t.Errorf("Update の呼び出し = %d 回, want 1", len(e.repo.updated))
		}
	})

	t.Run("競合は409のAppErrorになる", func(t *testing.T) {
		e := newUpdateEnv(t)
		e.repo.updateErr = domainerror.ErrOptimisticLockConflict

		_, err := e.exec(teacherOp(operatorID), targetID, "own_grade", version)
		if statusOf(t, err) != http.StatusConflict ||
			!errors.Is(err, domainerror.ErrOptimisticLockConflict) {
			t.Errorf("Execute() error = %v, want 409", err)
		}
	})
}

func TestUpdateTeacherPermission_staleVersion(t *testing.T) {
	version := ptr(targetVersion)

	t.Run("版が古くても自己更新が先に返りUpdateしない", func(t *testing.T) {
		e := newUpdateEnv(t)
		e.repo.updateErr = domainerror.ErrOptimisticLockConflict

		_, err := e.exec(teacherOp(operatorID), operatorID, "own_grade", version)
		e.wantNoUpdate(t, err, domainerrors.ErrSelfUpdateNotAllowed)
	})

	t.Run("版が古くても最後の有効教員が先に返りUpdateしない", func(t *testing.T) {
		e := newUpdateEnv(t)
		e.repo.updateErr = domainerror.ErrOptimisticLockConflict
		e.users.count = 0

		_, err := e.exec(teacherOp(operatorID), targetID, "own_grade", version)
		e.wantNoUpdate(t, err, domainerrors.ErrLastActiveTeacherProtected)
	})
}

func TestUpdateTeacherPermission_adminTarget(t *testing.T) {
	admin := dto.Operator{Kind: dto.OperatorKindAdmin, UserID: 1}
	school := uint(1)

	tests := []struct {
		name  string
		attrs *application.UserAttributes // nil なら属性が返らない（不存在）
	}{
		{name: "教員でない", attrs: &application.UserAttributes{
			UserID: targetID, Role: "student", HighSchoolID: &school,
		}},
		{name: "無効化済み", attrs: &application.UserAttributes{
			UserID: targetID, Role: "teacher", HighSchoolID: &school, Deactivated: true,
		}},
		{name: "所属校なし", attrs: &application.UserAttributes{UserID: targetID, Role: "teacher"}},
		{name: "不存在"},
	}

	for _, tt := range tests {
		t.Run("管理者経路で対象が"+tt.name+"ならErrTargetTeacherNotFound", func(t *testing.T) {
			e := newUpdateEnv(t)
			delete(e.users.attrs, targetID)
			if tt.attrs != nil {
				e.users.attrs[targetID] = *tt.attrs
			}

			_, err := e.exec(admin, targetID, "own_grade", ptr(targetVersion))
			e.wantNoUpdate(t, err, usecase.ErrTargetTeacherNotFound)
		})
	}
}
