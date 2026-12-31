// Package response は、task-management のレスポンスの型を定義します。
package response

import (
	"time"

	"github.com/yuta20253/edu-platform/go/internal/shared/pagination"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
)

// dateLayout は、レスポンスの日付の書式です。
const dateLayout = "2006/01/02"

// japanStandardTime は、完了日時を日付にするときのタイムゾーンです。
var japanStandardTime = time.FixedZone("Asia/Tokyo", 9*60*60)

// TaskResponse は、タスクと紐づく単元です。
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

// MetaResponse は、ページネーションの情報です。
type MetaResponse = pagination.Meta

// TaskListResponse は、タスクの一覧です。
type TaskListResponse struct {
	Tasks []TaskResponse `json:"tasks"`
	Meta  MetaResponse   `json:"meta"`
}

// MessageResponse は、作成・更新の結果のメッセージです。
type MessageResponse struct {
	Message string `json:"message"`
}

// NewTaskListResponse は、タスクの一覧のレスポンスを作ります。
// units は、一覧のタスクに紐づく単元の情報です。
func NewTaskListResponse(
	tasks []application.TaskWithUnits, units []application.UnitRef, meta MetaResponse,
) TaskListResponse {
	byID := unitsByID(units)
	items := make([]TaskResponse, 0, len(tasks))
	for _, t := range tasks {
		items = append(items, newTaskResponse(t, byID))
	}

	return TaskListResponse{Tasks: items, Meta: meta}
}

// NewTaskResponse は、タスクのレスポンスを作ります。情報の無い単元は含めません。
func NewTaskResponse(
	task application.TaskWithUnits, units []application.UnitRef,
) TaskResponse {
	return newTaskResponse(task, unitsByID(units))
}

func newTaskResponse(
	task application.TaskWithUnits, units map[uint]application.UnitRef,
) TaskResponse {
	res := newTaskFields(task.Task)
	res.Units = make([]UnitResponse, 0, len(task.UnitIDs))
	for _, id := range task.UnitIDs.Slice() {
		u, ok := units[id]
		if !ok {
			continue
		}
		res.Units = append(res.Units, UnitResponse{
			ID: u.ID, CourseID: u.CourseID, UnitName: u.UnitName,
			Course: newCourseResponse(u),
		})
	}

	return res
}

// newTaskFields は、単元を除くタスクの項目を作ります。
func newTaskFields(t *application.Task) TaskResponse {
	res := TaskResponse{
		ID: t.ID, UserID: t.UserID, Title: t.Title, Content: t.Content,
		DueDate:  formatDate(t.DueDate.Ptr()),
		Priority: t.Priority.String(), Status: t.Status.String(),
	}
	if t.GoalID != 0 {
		goalID := t.GoalID
		res.GoalID = &goalID
	}
	if t.CompletedAt != nil {
		local := t.CompletedAt.In(japanStandardTime)
		res.CompletedAt = formatDate(&local)
	}

	return res
}

func unitsByID(units []application.UnitRef) map[uint]application.UnitRef {
	byID := make(map[uint]application.UnitRef, len(units))
	for _, u := range units {
		byID[u.ID] = u
	}

	return byID
}

// newCourseResponse は、単元が属するコースを作ります。
func newCourseResponse(u application.UnitRef) CourseResponse {
	return CourseResponse{
		ID:          u.CourseID,
		LevelNumber: u.CourseLevelNumber,
		LevelName:   u.CourseLevelName,
	}
}

// formatDate は、t の日付を返します。
//
// 引数:
//   - t: 日時
//
// 戻り値:
//   - *string: 日付の文字列。t が nil の場合は nil
func formatDate(t *time.Time) *string {
	if t == nil {
		return nil
	}

	s := t.Format(dateLayout)

	return &s
}
