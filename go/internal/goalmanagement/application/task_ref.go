package application

import (
	"time"

	"gorm.io/gorm"
)

// TaskRefPriority は、タスクの優先度です。値は tasks.priority の整数です。
type TaskRefPriority int

const (
	// TaskRefPriorityVeryLow は very_low です。
	TaskRefPriorityVeryLow TaskRefPriority = iota + 1
	// TaskRefPriorityLow は low です。
	TaskRefPriorityLow
	// TaskRefPriorityNormal は normal です。
	TaskRefPriorityNormal
	// TaskRefPriorityHigh は high です。
	TaskRefPriorityHigh
	// TaskRefPriorityVeryHigh は very_high です。
	TaskRefPriorityVeryHigh
)

// String は優先度の名前を返します。宣言していない値は空文字列です。
func (p TaskRefPriority) String() string {
	switch p {
	case TaskRefPriorityVeryLow:
		return "very_low"
	case TaskRefPriorityLow:
		return "low"
	case TaskRefPriorityNormal:
		return "normal"
	case TaskRefPriorityHigh:
		return "high"
	case TaskRefPriorityVeryHigh:
		return "very_high"
	}

	return ""
}

// TaskRefStatus は、タスクの状態です。値は tasks.status の整数です。
type TaskRefStatus int

const (
	// TaskRefStatusNotStarted は未着手です。
	TaskRefStatusNotStarted TaskRefStatus = iota
	// TaskRefStatusInProgress は進行中です。
	TaskRefStatusInProgress
	// TaskRefStatusCompleted は完了です。
	TaskRefStatusCompleted
)

// String は状態の名前を返します。宣言していない値は空文字列です。
func (s TaskRefStatus) String() string {
	switch s {
	case TaskRefStatusNotStarted:
		return taskStatusNotStarted
	case TaskRefStatusInProgress:
		return "in_progress"
	case TaskRefStatusCompleted:
		return taskStatusCompleted
	}

	return ""
}

// TaskRef は、目標に表示するタスクの参照モデルです。書き込みには使いません。
type TaskRef struct {
	ID          uint
	UserID      uint
	GoalID      *uint
	Title       string
	Content     string
	Priority    TaskRefPriority
	Status      TaskRefStatus
	DueDate     *time.Time
	CompletedAt *time.Time
	DeletedAt   gorm.DeletedAt
	// UnitIDs は task_units から詰める、紐づく単元の識別子です。
	UnitIDs []uint `gorm:"-"`
}

// TableName は tasks テーブルを指します。
func (TaskRef) TableName() string { return "tasks" }
