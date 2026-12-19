// Package response は、master-data Context のレスポンスの本文を表す型を提供します。
package response

// PrefectureResponse は、都道府県のレスポンスです。住所に含まれる都道府県にも使います。
type PrefectureResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
