package response

// GradeResponse は、学年のレスポンスです。high_school_id は含めません。
type GradeResponse struct {
	ID          uint   `json:"id"`
	Year        int    `json:"year"`
	DisplayName string `json:"display_name"`
}
