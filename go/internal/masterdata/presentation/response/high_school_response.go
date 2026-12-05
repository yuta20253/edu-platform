package response

// HighSchoolResponse は、高校のレスポンスです。
// school_code・prefecture_id は含めません。school_code は公開操作でのみ返し、HTTP経由で外部へ出しません。
type HighSchoolResponse struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	CSVManaged bool   `json:"csv_managed"`
}
