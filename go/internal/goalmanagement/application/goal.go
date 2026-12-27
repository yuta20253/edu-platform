package application

import (
	"errors"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Goal は、生徒の学習目標です。
type Goal struct {
	ID          uint
	UserID      uint
	Title       string
	Description *string
	DueDate     DueDate
	Status      GoalStatus
	DeletedAt   gorm.DeletedAt
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// GoalWithTasks は、目標と、紐づくタスクです。
type GoalWithTasks struct {
	Goal  *Goal
	Tasks []TaskRef
}

// GoalRef は、他Contextへ渡す目標の参照です。期限日が未設定の場合、DueDate は nil です。
type GoalRef struct {
	ID      uint
	DueDate *time.Time
}

// GoalSchedule は、他Contextへ渡す目標の予定です。
type GoalSchedule struct {
	ID      uint
	Title   string
	DueDate time.Time
	Status  string
}

// Validate は、項目を検証します。失敗はすべてまとめて返します。
func (g *Goal) Validate() error {
	var errs []error
	if strings.TrimSpace(g.Title) == "" {
		errs = append(errs, ErrTitleRequired)
	}
	if g.DueDate.IsZero() {
		errs = append(errs, ErrDueDateRequired)
	}
	if !g.Status.IsValid() {
		errs = append(errs, ErrInvalidGoalStatus)
	}

	return errors.Join(errs...)
}

// CanDelete は、削除してよいかを判定します。
// 未着手でないタスクがある場合は ErrGoalHasActiveTasks です。
func (g Goal) CanDelete(taskStatuses TaskStatusSet) error {
	started := func(s string) bool { return s != taskStatusNotStarted }
	if slices.ContainsFunc(taskStatuses, started) {
		return ErrGoalHasActiveTasks
	}

	return nil
}

// DecideStatus は、紐づくタスクの状態から、あるべき状態を返します。
func (g Goal) DecideStatus(taskStatuses TaskStatusSet) GoalStatus {
	return NewGoalStatusPolicy().Decide(taskStatuses)
}

// ApplyStatus は、状態を反映します。
func (g *Goal) ApplyStatus(s GoalStatus) {
	g.Status = s
}
