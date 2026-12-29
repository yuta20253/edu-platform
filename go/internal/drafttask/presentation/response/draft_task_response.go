// Package response は、draft-task のレスポンスの型を定義します。
package response

import (
	"time"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
)

// dateLayout は、レスポンスの日付の書式です。
const dateLayout = "2006/01/02"

// japanStandardTime は、完了日時を日付にするときのタイムゾーンです。
var japanStandardTime = time.FixedZone("Asia/Tokyo", 9*60*60)

// DraftTaskResponse は、下書きタスクです。
type DraftTaskResponse struct {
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

// UnitResponse は、下書きタスクに紐づく単元です。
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

// NewDraftTaskResponse は、下書きタスクのレスポンスを作ります。
func NewDraftTaskResponse(
	draftTask application.DraftTask, units []application.UnitRef,
) DraftTaskResponse {
	// 単元が無い場合も、null ではなく [] を返す
	items := make([]UnitResponse, 0, len(units))
	for _, u := range units {
		items = append(items, UnitResponse{
			ID: u.ID, CourseID: u.CourseID, UnitName: u.UnitName,
			Course: CourseResponse{
				ID: u.CourseID, LevelNumber: u.CourseLevelNumber, LevelName: u.CourseLevelName,
			},
		})
	}

	res := DraftTaskResponse{
		ID: draftTask.ID, UserID: draftTask.UserID, GoalID: draftTask.GoalID,
		Title: draftTask.Title, Content: draftTask.Content,
		Priority: draftTask.Priority.String(), Status: draftTask.Status.String(), Units: items,
	}
	if !draftTask.DueDate.IsZero() {
		due := draftTask.DueDate.String()
		res.DueDate = &due
	}
	if draftTask.CompletedAt != nil {
		completed := draftTask.CompletedAt.In(japanStandardTime).Format(dateLayout)
		res.CompletedAt = &completed
	}

	return res
}
