package application

import "time"

// TaskUnitLink は、タスクと単元の紐づきです。
type TaskUnitLink struct {
	ID        uint
	TaskID    uint
	UnitID    uint
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName は task_units テーブルを指します。
func (TaskUnitLink) TableName() string { return "task_units" }
