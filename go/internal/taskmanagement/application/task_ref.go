package application

import (
	"time"

	"gorm.io/gorm"
)

// TaskWithUnits は、タスクと、紐づく単元の識別子です。
type TaskWithUnits struct {
	Task    *Task
	UnitIDs UnitIDSet
}

// taskWithLinks は、紐づく単元とまとめて読み込むためのタスクの行です。
type taskWithLinks struct {
	Task
	Links []TaskUnitLink `gorm:"foreignKey:TaskID"`
}

// TaskRef は、他Contextへ渡すタスクの参照です。目標が無い場合、GoalID は nil です。
type TaskRef struct {
	AlreadyCompleted bool
	GoalID           *uint
}

// TaskSchedule は、他Contextへ渡すタスクの予定です。
type TaskSchedule struct {
	ID      uint
	Title   string
	DueDate time.Time
	Status  string
}

// TaskCountCondition は、件数を数える条件です。指定した項目だけを条件にします。
type TaskCountCondition struct {
	UserID      *uint
	UserIDs     []uint
	DueDateFrom *time.Time
	DueDateTo   *time.Time
}

// TaskCountStats は、タスクの総件数と完了件数です。
type TaskCountStats struct {
	Total     int64
	Completed int64
}

// TableName は tasks テーブルを指します。
func (taskWithLinks) TableName() string { return "tasks" }

func (t *taskWithLinks) withUnits() TaskWithUnits {
	ids := make(UnitIDSet, len(t.Links))
	for _, l := range t.Links {
		ids[l.UnitID] = struct{}{}
	}

	return TaskWithUnits{Task: &t.Task, UnitIDs: ids}
}

// scope は、指定した項目の条件を query に加えます。
//
// 引数:
//   - query: 元の検索条件
//
// 戻り値:
//   - *gorm.DB: 条件を加えた検索条件
func (c TaskCountCondition) scope(query *gorm.DB) *gorm.DB {
	if c.UserID != nil {
		query = query.Where("user_id = ?", *c.UserID)
	}
	if c.UserIDs != nil {
		query = query.Where("user_id IN ?", c.UserIDs)
	}
	// 時刻とタイムゾーンで境界の日がずれないように、日付の文字列で比較する
	if c.DueDateFrom != nil {
		query = query.Where("due_date >= ?", c.DueDateFrom.Format(time.DateOnly))
	}
	if c.DueDateTo != nil {
		query = query.Where("due_date <= ?", c.DueDateTo.Format(time.DateOnly))
	}

	return query
}
