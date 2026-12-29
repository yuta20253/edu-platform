package response

import "github.com/yuta20253/edu-platform/go/internal/curriculum/application"

// UnitDetailResponse は、生徒に返す単元の詳細です。日時の項目は持ちません。
type UnitDetailResponse struct {
	ID       uint                 `json:"id"`
	CourseID uint                 `json:"course_id"`
	UnitName string               `json:"unit_name"`
	Course   CourseInUnitResponse `json:"course"`
}

// CourseInUnitResponse は、単元の詳細に含むコースです。
type CourseInUnitResponse struct {
	ID          uint   `json:"id"`
	LevelNumber int    `json:"level_number"`
	LevelName   string `json:"level_name"`
}

// NewUnitDetailResponse は、単元の詳細をレスポンスへ変換します。
func NewUnitDetailResponse(detail application.StudentUnitDetail) UnitDetailResponse {
	return UnitDetailResponse{
		ID: detail.ID, CourseID: detail.CourseID, UnitName: detail.UnitName,
		Course: CourseInUnitResponse(detail.Course),
	}
}
