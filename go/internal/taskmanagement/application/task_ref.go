package application

import "time"

// TaskWithUnits は、タスクと、紐づく単元の識別子です。
type TaskWithUnits struct {
	Task    *Task
	UnitIDs UnitIDSet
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
