// Package response は、curriculum Context のレスポンスの型を提供します。
package response

import (
	"time"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/application"
)

// timeLayout は、日時の形式です（ミリ秒まで。例: 2026-01-01T09:00:00.000+09:00）。
const timeLayout = "2006-01-02T15:04:05.000-07:00"

// jst は、日時を出力するタイムゾーンです。
var jst = time.FixedZone("Asia/Tokyo", 9*60*60)

// CourseResponse は、コース一覧の1件です。
type CourseResponse struct {
	ID          uint           `json:"id"`
	SubjectID   *uint          `json:"subject_id"`
	LevelNumber int            `json:"level_number"`
	LevelName   string         `json:"level_name"`
	Description *string        `json:"description"`
	DeletedAt   *string        `json:"deleted_at"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
	Units       []UnitResponse `json:"units"`
}

// UnitResponse は、コース一覧に含む単元です。
type UnitResponse struct {
	ID        uint    `json:"id"`
	CourseID  uint    `json:"course_id"`
	UnitName  string  `json:"unit_name"`
	DeletedAt *string `json:"deleted_at"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// NewCourseResponses は、コースの一覧をレスポンスへ変換します。空の場合は空のスライスです。
func NewCourseResponses(courses []application.CourseWithUnits) []CourseResponse {
	res := make([]CourseResponse, 0, len(courses))
	for _, c := range courses {
		units := make([]UnitResponse, 0, len(c.Units))
		for _, u := range c.Units {
			units = append(units, UnitResponse{
				ID: u.ID, CourseID: u.CourseID, UnitName: u.UnitName,
				DeletedAt: formatNullableTime(u.DeletedAt),
				CreatedAt: formatTime(u.CreatedAt), UpdatedAt: formatTime(u.UpdatedAt),
			})
		}
		res = append(res, CourseResponse{
			ID: c.ID, SubjectID: c.SubjectID, LevelNumber: c.LevelNumber,
			LevelName: c.LevelName, Description: c.Description,
			DeletedAt: formatNullableTime(c.DeletedAt),
			CreatedAt: formatTime(c.CreatedAt), UpdatedAt: formatTime(c.UpdatedAt),
			Units: units,
		})
	}

	return res
}

func formatTime(t time.Time) string {
	return t.In(jst).Format(timeLayout)
}

func formatNullableTime(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := formatTime(*t)

	return &s
}
