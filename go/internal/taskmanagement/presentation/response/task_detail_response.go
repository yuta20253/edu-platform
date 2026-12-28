package response

import "github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"

// TaskDetailResponse は、タスクの詳細です。項目は TaskResponse と同じで、単元だけが異なります。
type TaskDetailResponse struct {
	TaskResponse
	Units []UnitDetailResponse `json:"units"`
}

// UnitDetailResponse は、詳細の単元です。学習を開始したかを持ちます。
type UnitDetailResponse struct {
	ID       uint                 `json:"id"`
	CourseID uint                 `json:"course_id"`
	UnitName string               `json:"unit_name"`
	Course   CourseDetailResponse `json:"course"`
	Started  bool                 `json:"started"`
}

// CourseDetailResponse は、詳細の単元が属するコースです。
type CourseDetailResponse struct {
	CourseResponse
	SubjectName string `json:"subject_name"`
}

// NewTaskDetailResponse は、タスクの詳細のレスポンスを作ります。
// started は、学習を開始した単元です。情報の無い単元は含めません。
func NewTaskDetailResponse(
	task application.TaskWithUnits, units []application.UnitRef, started application.UnitIDSet,
) TaskDetailResponse {
	byID := unitsByID(units)
	res := TaskDetailResponse{
		TaskResponse: newTaskFields(task.Task),
		Units:        make([]UnitDetailResponse, 0, len(task.UnitIDs)),
	}
	for _, id := range task.UnitIDs.Slice() {
		u, ok := byID[id]
		if !ok {
			continue
		}
		_, isStarted := started[id]
		res.Units = append(res.Units, newUnitDetailResponse(u, isStarted))
	}

	return res
}

func newUnitDetailResponse(u application.UnitRef, started bool) UnitDetailResponse {
	return UnitDetailResponse{
		ID:       u.ID,
		CourseID: u.CourseID,
		UnitName: u.UnitName,
		Course: CourseDetailResponse{
			CourseResponse: newCourseResponse(u),
			SubjectName:    u.CourseSubjectName,
		},
		Started: started,
	}
}
