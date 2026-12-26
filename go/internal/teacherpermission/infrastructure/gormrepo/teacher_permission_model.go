// Package gormrepo は teacher-permission Context の Repository実装とGORMモデルを定義します。
package gormrepo

import (
	"time"

	"gorm.io/plugin/optimisticlock"
)

// TeacherPermissionModel は teacher_permissions テーブルに対応するGORMモデルです。
// grade_scope はRailsのenumの整数で保持します（own_grade=0・all_grades=1）。
type TeacherPermissionModel struct {
	ID                  uint
	UserID              uint
	GradeScope          int
	ManageOtherTeachers bool
	// LockVersion は更新の条件に使う版です。更新が成功すると、GORMが1つ進めます。
	LockVersion optimisticlock.Version `gorm:"column:lock_version"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TableName はテーブル名を返します。
func (TeacherPermissionModel) TableName() string {
	return "teacher_permissions"
}
