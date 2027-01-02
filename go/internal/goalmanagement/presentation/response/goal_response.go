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
	ID          uint    `json:"id"`
	UserID      uint    `json:"user_id"`
	GoalID      *uint   `json:"goal_id"`
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	DueDate     *string `json:"due_date"`
	Priority    string  `json:"priority"`
	Status      string  `json:"status"`
	CompletedAt *string `json:"completed_at"`
}

// GoalListResponse は、目標の一覧です。
type GoalListResponse struct {
	Goals []GoalResponse  `json:"goals"`
	Meta  pagination.Meta `json:"meta"`
}

// NewGoalListResponse は、目標の一覧のレスポンスを作ります。
func NewGoalListResponse(
	goals []application.GoalWithTasks, meta pagination.Meta,
) GoalListResponse {
	summaries := application.NewGoalSummaries(goals)
	items := make([]GoalResponse, 0, len(summaries))
	for _, g := range summaries {
		items = append(items, newGoalResponse(g))
	}

	return GoalListResponse{Goals: items, Meta: meta}
}

// NewGoalResponse は、目標のレスポンスを作ります。
func NewGoalResponse(goal application.GoalWithTasks) GoalResponse {
	return newGoalResponse(application.NewGoalSummaries([]application.GoalWithTasks{goal})[0])
}

func newGoalResponse(g application.GoalSummary) GoalResponse {
	tasks := make([]TaskRefResponse, 0, len(g.Tasks))
	for _, t := range g.Tasks {
		tasks = append(tasks, TaskRefResponse{
			ID: t.ID, UserID: t.UserID, GoalID: t.GoalID, Title: t.Title, Content: t.Content,
			DueDate: t.DueDate, Priority: t.Priority, Status: t.Status,
			CompletedAt: t.CompletedAt,
		})
	}

	return GoalResponse{
		ID: g.ID, Title: g.Title, Description: g.Description,
		Status: g.Status, DueDate: g.DueDate, Tasks: tasks,
	}
}
