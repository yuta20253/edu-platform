// Package infrastructure は、curriculum Context が所有する学習内容（コース・単元・問題）を
// 読む検索関数を提供します。
package infrastructure

import "time"

// 論理削除済みの行も返す検索があるため、各型の DeletedAt には、deleted_at IS NULL を自動で付ける
// gorm.DeletedAt を使わない。除外する検索では条件を明示する。

// CourseRow は courses テーブルの行です。
type CourseRow struct {
	ID          uint
	SubjectID   *uint
	LevelNumber int
	LevelName   string
	Description *string
	DeletedAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Units       []UnitRow `gorm:"foreignKey:CourseID"`
}

// TableName は対応するテーブル名を返します。
func (CourseRow) TableName() string { return "courses" }

// SubjectRow は subjects テーブルの行です。
type SubjectRow struct {
	ID   uint
	Name string
}

// TableName は対応するテーブル名を返します。
func (SubjectRow) TableName() string { return "subjects" }

// CourseWithSubjectRow は、コースと科目名を結合した行です。
// 科目の無いコースでは SubjectID と SubjectName が nil になります。
type CourseWithSubjectRow struct {
	ID          uint
	SubjectID   *uint
	SubjectName *string
	LevelNumber int
	LevelName   string
	Description *string
	CreatedAt   time.Time
}

// SearchCoursesParams は、コースの検索の条件です。
type SearchCoursesParams struct {
	SubjectID *uint
	Keyword   string
	Sort      string
	Order     string
	Page      int
	PerPage   int
}
