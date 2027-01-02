// Package response は、dashboard のレスポンスの型を定義します。
package response

import "github.com/yuta20253/edu-platform/go/internal/dashboard/application"

// DashboardResponse は、ダッシュボードの情報です。
type DashboardResponse struct {
	Goals            []GoalResponse `json:"goals"`
	TodayAnswerCount int            `json:"today_answer_count"`
}

// GoalResponse は、目標と紐づくタスクです。
type GoalResponse struct {
	ID          uint           `json:"id"`
	Title       string         `json:"title"`
	Description *string        `json:"description"`
	Status      string         `json:"status"`
	DueDate     *string        `json:"due_date"`
	Tasks       []TaskResponse `json:"tasks"`
}

// TaskResponse は、目標に紐づくタスクです。
type TaskResponse struct {
	ID          uint           `json:"id"`
	UserID      uint           `json:"user_id"`
	GoalID      *uint          `json:"goal_id"`
	Title       string         `json:"title"`
	Content     string         `json:"content"`
	DueDate     *string        `json:"due_date"`
	Priority    string         `json:"priority"`
	Status      string         `json:"status"`
	CompletedAt *string        `json:"completed_at"`
	Units       []UnitResponse `json:"units"`
}

// UnitResponse は、タスクに紐づく単元です。
type UnitResponse struct {
	ID       uint           `json:"id"`
	CourseID uint           `json:"course_id"`
	UnitName string         `json:"unit_name"`
	Course   CourseResponse `json:"course"`
}

// CourseResponse は、単元が属するコースです。
type CourseResponse struct {
	ID          uint   `json:"id"`
	LevelNumber int    `json:"level_number"`
	LevelName   string `json:"level_name"`
}

// NewDashboardResponse は、ダッシュボードのレスポンスを作ります。一覧は空でも配列にします。
func NewDashboardResponse(data *application.DashboardData) DashboardResponse {
	goals := make([]GoalResponse, 0, len(data.Goals))
	for _, g := range data.Goals {
		tasks := make([]TaskResponse, 0, len(g.Tasks))
		for _, t := range g.Tasks {
			tasks = append(tasks, newTaskResponse(t))
		}
		goals = append(goals, GoalResponse{
			ID: g.ID, Title: g.Title, Description: g.Description,
			Status: g.Status, DueDate: g.DueDate, Tasks: tasks,
		})
	}

	return DashboardResponse{Goals: goals, TodayAnswerCount: data.TodayAnswerCount}
}

func newTaskResponse(t application.TaskSummary) TaskResponse {
	units := make([]UnitResponse, 0, len(t.Units))
	for _, u := range t.Units {
		units = append(units, UnitResponse{
			ID: u.ID, CourseID: u.CourseID, UnitName: u.UnitName,
			Course: CourseResponse{
				ID: u.Course.ID, LevelNumber: u.Course.LevelNumber, LevelName: u.Course.LevelName,
			},
		})
	}

	return TaskResponse{
		ID: t.ID, UserID: t.UserID, GoalID: t.GoalID, Title: t.Title, Content: t.Content,
		DueDate: t.DueDate, Priority: t.Priority, Status: t.Status,
		CompletedAt: t.CompletedAt, Units: units,
	}
}
