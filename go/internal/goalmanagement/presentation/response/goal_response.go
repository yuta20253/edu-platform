// Package response は、goal-management のレスポンスの型を定義します。
package response

import (
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/pagination"
)

// GoalResponse は、目標と紐づくタスクです。
type GoalResponse struct {
	ID          uint              `json:"id"`
	Title       string            `json:"title"`
	Description *string           `json:"description"`
	Status      string            `json:"status"`
	DueDate     *string           `json:"due_date"`
	Tasks       []TaskRefResponse `json:"tasks"`
}

// TaskRefResponse は、目標に紐づくタスクです。
type TaskRefResponse struct {
	ID          uint              `json:"id"`
	UserID      uint              `json:"user_id"`
	GoalID      *uint             `json:"goal_id"`
	Title       string            `json:"title"`
	Content     string            `json:"content"`
	DueDate     *string           `json:"due_date"`
	Priority    string            `json:"priority"`
	Status      string            `json:"status"`
	CompletedAt *string           `json:"completed_at"`
	Units       []UnitRefResponse `json:"units"`
}

// UnitRefResponse は、タスクに紐づく単元です。
type UnitRefResponse struct {
	ID       uint               `json:"id"`
	CourseID uint               `json:"course_id"`
	UnitName string             `json:"unit_name"`
	Course   UnitCourseResponse `json:"course"`
}

// UnitCourseResponse は、単元が属するコースです。
type UnitCourseResponse struct {
	ID          uint   `json:"id"`
	LevelNumber int    `json:"level_number"`
	LevelName   string `json:"level_name"`
}

// GoalListResponse は、目標の一覧です。
type GoalListResponse struct {
	Goals []GoalResponse  `json:"goals"`
	Meta  pagination.Meta `json:"meta"`
}

// NewGoalListResponse は、目標の一覧のレスポンスを作ります。
// units は、一覧のタスクに紐づく単元の情報です。
func NewGoalListResponse(
	goals []application.GoalWithTasks, units []application.UnitRef, meta pagination.Meta,
) GoalListResponse {
	summaries := application.NewGoalSummaries(goals, units)
	items := make([]GoalResponse, 0, len(summaries))
	for _, g := range summaries {
		items = append(items, newGoalResponse(g))
	}

	return GoalListResponse{Goals: items, Meta: meta}
}

// NewGoalResponse は、目標のレスポンスを作ります。
// units は、タスクに紐づく単元の情報です。情報の無い単元は含めません。
func NewGoalResponse(
	goal application.GoalWithTasks, units []application.UnitRef,
) GoalResponse {
	summaries := application.NewGoalSummaries([]application.GoalWithTasks{goal}, units)

	return newGoalResponse(summaries[0])
}

func newGoalResponse(g application.GoalSummary) GoalResponse {
	tasks := make([]TaskRefResponse, 0, len(g.Tasks))
	for _, t := range g.Tasks {
		tasks = append(tasks, newTaskRefResponse(t))
	}

	return GoalResponse{
		ID: g.ID, Title: g.Title, Description: g.Description,
		Status: g.Status, DueDate: g.DueDate, Tasks: tasks,
	}
}

func newTaskRefResponse(t application.TaskSummary) TaskRefResponse {
	units := make([]UnitRefResponse, 0, len(t.Units))
	for _, u := range t.Units {
		units = append(units, UnitRefResponse{
			ID: u.ID, CourseID: u.CourseID, UnitName: u.UnitName,
			Course: UnitCourseResponse{
				ID: u.Course.ID, LevelNumber: u.Course.LevelNumber, LevelName: u.Course.LevelName,
			},
		})
	}

	return TaskRefResponse{
		ID: t.ID, UserID: t.UserID, GoalID: t.GoalID, Title: t.Title, Content: t.Content,
		DueDate: t.DueDate, Priority: t.Priority, Status: t.Status,
		CompletedAt: t.CompletedAt, Units: units,
	}
}
