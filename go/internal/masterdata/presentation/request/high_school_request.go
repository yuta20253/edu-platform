package request

// SearchHighSchoolsRequest は、高校検索のクエリパラメータです。
// PrefectureID は未指定・空文字・空白のみをHandlerが nil にし、それ以外は ParseID で解釈します。
type SearchHighSchoolsRequest struct {
	PrefectureID string `form:"prefecture_id"`
	Keyword      string `form:"keyword"`
}
