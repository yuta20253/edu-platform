package gormrepo

import (
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

// teacherRow は、users を起点に teacher_permissions を左結合した1行です。
// 権限レコードが無い教員では、PermissionID 以降が nil になります。
type teacherRow struct {
	UserID              uint
	Name                *string
	NameKana            *string
	HighSchoolID        uint
	PermissionID        *uint
	GradeScope          *int
	ManageOtherTeachers *bool
	LockVersion         *int
}

// grade_scope 列の整数と、valueobject.GradeScope の文字列の対応です（Railsのenumと一致させる）。
const (
	gradeScopeOwnGrade  = 0
	gradeScopeAllGrades = 1
)

const teacherRowColumns = "users.id AS user_id, users.name, users.name_kana, " +
	"users.high_school_id, teacher_permissions.id AS permission_id, " +
	"teacher_permissions.grade_scope, teacher_permissions.manage_other_teachers, " +
	"teacher_permissions.lock_version"

// toRecord は、結合した1行を TeacherPermissionRecord へ変換します。
//
// 引数:
//   - row: 教員と権限を結合した行
//
// 戻り値:
//   - repository.TeacherPermissionRecord: 教員と権限の記録。権限レコードが無ければ Permission は nil
//   - error: 失敗の内容
func toRecord(row teacherRow) (repository.TeacherPermissionRecord, error) {
	record := repository.TeacherPermissionRecord{
		TeacherID:       row.UserID,
		TeacherName:     deref(row.Name),
		TeacherNameKana: deref(row.NameKana),
	}

	if row.PermissionID == nil {
		return record, nil
	}

	permission, err := toEntity(row)
	if err != nil {
		return repository.TeacherPermissionRecord{}, err
	}

	record.Permission = permission

	return record, nil
}

// toEntity は、権限レコードのある行を entity.TeacherPermission へ変換します。
//
// 引数:
//   - row: 教員と権限を結合した行
//
// 戻り値:
//   - *entity.TeacherPermission: 教員の権限
//   - error: 失敗の内容
func toEntity(row teacherRow) (*entity.TeacherPermission, error) {
	column := 0
	if row.GradeScope != nil {
		column = *row.GradeScope
	}

	scope, err := toGradeScope(column)
	if err != nil {
		return nil, err
	}

	manage := row.ManageOtherTeachers != nil && *row.ManageOtherTeachers

	permission, err := entity.NewTeacherPermission(
		*row.PermissionID, row.UserID, row.HighSchoolID,
		scope, valueobject.NewManageOtherTeachersFlag(manage),
	)
	if err != nil {
		return nil, fmt.Errorf("教員の権限(user_id=%d)を組み立てられません: %w", row.UserID, err)
	}

	if row.LockVersion != nil {
		permission.LockVersion = *row.LockVersion
	}

	return permission, nil
}

func toGradeScope(column int) (valueobject.GradeScope, error) {
	switch column {
	case gradeScopeOwnGrade:
		return valueobject.NewGradeScope("own_grade")
	case gradeScopeAllGrades:
		return valueobject.NewGradeScope("all_grades")
	default:
		return valueobject.GradeScope{}, fmt.Errorf("未知のgrade_scopeの値です: %d", column)
	}
}

func toGradeScopeColumn(scope valueobject.GradeScope) (int, error) {
	switch scope.String() {
	case "own_grade":
		return gradeScopeOwnGrade, nil
	case "all_grades":
		return gradeScopeAllGrades, nil
	default:
		return 0, fmt.Errorf("未知のgrade_scopeです: %q", scope.String())
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
