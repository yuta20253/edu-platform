// Package entity は teacher-permission Context の Entity を定義します。
package entity

import (
	"errors"

	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/domain/valueobject"
)

var errTeacherIDRequired = errors.New("TeacherIDは0を指定できません")

// TeacherPermission は教員1人の権限設定です。
type TeacherPermission struct {
	// ID は teacher_permissions.id です。
	ID uint
	// TeacherID は権限の帰属先の教員です。
	TeacherID uint
	// HighSchoolID は教員の所属校です。同校であるかの判定に使います。
	HighSchoolID        uint
	GradeScope          valueobject.GradeScope
	ManageOtherTeachers valueobject.ManageOtherTeachersFlag
	// LockVersion は更新の競合を検出するための版です。一致の判定はRepositoryが行います。
	LockVersion int
}

// NewTeacherPermission は TeacherPermission を生成します。teacherID が0の場合はエラーです。
// LockVersion は永続化の関心のため、生成後に呼び出し側が設定します。
func NewTeacherPermission(
	id, teacherID, highSchoolID uint,
	gradeScope valueobject.GradeScope,
	manageOtherTeachers valueobject.ManageOtherTeachersFlag,
) (*TeacherPermission, error) {
	if teacherID == 0 {
		return nil, errTeacherIDRequired
	}

	return &TeacherPermission{
		ID:                  id,
		TeacherID:           teacherID,
		HighSchoolID:        highSchoolID,
		GradeScope:          gradeScope,
		ManageOtherTeachers: manageOtherTeachers,
	}, nil
}

// UpdateGradeScope は、学年閲覧範囲を更新します。
//
// 引数:
//   - newScope: 新しい学年閲覧範囲
func (p *TeacherPermission) UpdateGradeScope(newScope valueobject.GradeScope) {
	p.GradeScope = newScope
}

// UpdateManageOtherTeachers は、他教員管理権限を更新します。
//
// 引数:
//   - newFlag: 新しい他教員管理権限
func (p *TeacherPermission) UpdateManageOtherTeachers(newFlag valueobject.ManageOtherTeachersFlag) {
	p.ManageOtherTeachers = newFlag
}

// CanManageOtherTeachers は、保有する権限で他教員を管理できるかを返します。
//
// 戻り値:
//   - bool: 管理できれば真
func (p *TeacherPermission) CanManageOtherTeachers() bool {
	return p.ManageOtherTeachers.CanManage()
}
