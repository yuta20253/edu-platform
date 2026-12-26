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
