package request

import (
	"log/slog"
	"net/http"
)

// SearchAddressesRequest は、住所検索のクエリパラメータです。
// PrefectureID を string で受けるのは、整数として解釈できない値を422にせず、ParseID で解釈するためです。
// 未指定・空文字・空白のみの判定はHandlerが行うため、binding:"required" は使いません。
type SearchAddressesRequest struct {
	PrefectureID string `form:"prefecture_id"`
	City         string `form:"city"`
	Town         string `form:"town"`
}

// prefectureRequiredMessage は、Rails現行の文言です。
const prefectureRequiredMessage = "都道府県は必須です。"

// PrefectureRequiredError は、住所検索で都道府県が未指定・空文字・空白のみのときのエラーです。
// Rails現行との互換のため、422ではなく400を返します。
type PrefectureRequiredError struct{}

// NewPrefectureRequiredError は PrefectureRequiredError を返します。
func NewPrefectureRequiredError() *PrefectureRequiredError {
	return &PrefectureRequiredError{}
}

// Error はエラーメッセージを返します。
func (*PrefectureRequiredError) Error() string { return prefectureRequiredMessage }

// StatusCode は400を返します。
func (*PrefectureRequiredError) StatusCode() int { return http.StatusBadRequest }

// LogLevel は slog.LevelInfo を返します。
func (*PrefectureRequiredError) LogLevel() slog.Level { return slog.LevelInfo }
