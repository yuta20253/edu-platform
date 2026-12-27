// Package response は、goal-management のレスポンスの型を定義します。
package response

import (
	"time"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/shared/pagination"
)

// dateLayout は、レスポンスの日付の書式です。
const dateLayout = "2006/01/02"

// japanStandardTime は、完了日時を日付にするときのタイムゾーンです。
var japanStandardTime = time.FixedZone("Asia/Tokyo", 9*60*60)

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
	byID := unitsByID(units)
	items := make([]GoalResponse, 0, len(goals))
	for _, g := range goals {
		items = append(items, newGoalResponse(g, byID))
	}

	return GoalListResponse{Goals: items, Meta: meta}
}

// NewGoalResponse は、目標のレスポンスを作ります。
// units は、タスクに紐づく単元の情報です。情報の無い単元は含めません。
func NewGoalResponse(
	goal application.GoalWithTasks, units []application.UnitRef,
) GoalResponse {
	return newGoalResponse(goal, unitsByID(units))
}

func unitsByID(units []application.UnitRef) map[uint]application.UnitRef {
	byID := make(map[uint]application.UnitRef, len(units))
	for _, u := range units {
		byID[u.ID] = u
	}

	return byID
}

func newGoalResponse(
	goal application.GoalWithTasks, units map[uint]application.UnitRef,
) GoalResponse {
	g := goal.Goal
	tasks := make([]TaskRefResponse, 0, len(goal.Tasks))
	for _, t := range goal.Tasks {
		tasks = append(tasks, newTaskRefResponse(t, units))
	}

	var dueDate *string
	if !g.DueDate.IsZero() {
		s := g.DueDate.String()
		dueDate = &s
	}

	return GoalResponse{
		ID: g.ID, Title: g.Title, Description: g.Description,
		Status: g.Status.String(), DueDate: dueDate, Tasks: tasks,
	}
}

func newTaskRefResponse(
	t application.TaskRef, units map[uint]application.UnitRef,
) TaskRefResponse {
	refs := make([]UnitRefResponse, 0, len(t.UnitIDs))
	for _, id := range t.UnitIDs {
		u, ok := units[id]
		if !ok {
			continue
		}
		refs = append(refs, UnitRefResponse{
			ID: u.ID, CourseID: u.CourseID, UnitName: u.UnitName,
			Course: UnitCourseResponse{
				ID: u.CourseID, LevelNumber: u.CourseLevelNumber, LevelName: u.CourseLevelName,
			},
		})
	}

	var completedAt *time.Time
	if t.CompletedAt != nil {
		local := t.CompletedAt.In(japanStandardTime)
		completedAt = &local
	}

	return TaskRefResponse{
		ID: t.ID, UserID: t.UserID, GoalID: t.GoalID, Title: t.Title, Content: t.Content,
		DueDate: formatDate(t.DueDate), Priority: t.Priority.String(), Status: t.Status.String(),
		CompletedAt: formatDate(completedAt), Units: refs,
	}
}

// formatDate は、t の日付を返します。nil の場合は nil です。
func formatDate(t *time.Time) *string {
	if t == nil {
		return nil
	}

	s := t.Format(dateLayout)

	return &s
}
