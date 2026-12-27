package infrastructure

import "time"

// UnitRow は units テーブルの行です。
type UnitRow struct {
	ID        uint
	CourseID  uint
	UnitName  string
	DeletedAt *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName は対応するテーブル名を返します。
func (UnitRow) TableName() string { return "units" }

// UnitWithCourseRow は、単元と所属コースのレベルを結合した行です。
type UnitWithCourseRow struct {
	ID          uint
	CourseID    uint
	UnitName    string
	DeletedAt   *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	LevelNumber int
	LevelName   string
}

// UnitDetailRow は、単元と所属コース・科目を結合し、問題と子の行を持つ行です。
// 科目の無いコースでは SubjectID と SubjectName が nil になります。
type UnitDetailRow struct {
	ID          uint
	CourseID    uint
	UnitName    string
	SubjectID   *uint
	SubjectName *string
	LevelName   string
	LevelNumber int
	Questions   []QuestionRow `gorm:"foreignKey:UnitID"`
}
