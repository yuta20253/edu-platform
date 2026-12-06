// Package response は authentication Context のレスポンス本文の型を定義します。
package response

// MessageResponse は処理結果のメッセージのみを返すレスポンスです。
type MessageResponse struct {
	Message string `json:"message"`
}
