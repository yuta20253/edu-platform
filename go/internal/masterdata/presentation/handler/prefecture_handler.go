// Package handler は、master-data Context のHTTPリクエストを処理するHandlerを提供します。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/application"
	"github.com/yuta20253/edu-platform/go/internal/masterdata/presentation/response"
)

// PrefectureHandler は、都道府県一覧のHandlerです。
type PrefectureHandler struct {
	masterDataService *application.Service
}

// NewPrefectureHandler は PrefectureHandler を返します。
func NewPrefectureHandler(masterDataService *application.Service) *PrefectureHandler {
	return &PrefectureHandler{masterDataService: masterDataService}
}

// Index は、都道府県の一覧を全件返します（GET /api/v1/prefectures）。
//
// 概要:
// 結果は JSON 配列です。未認証でも呼ばれるため、操作者を取得しません。
//
// 引数:
//   - c: リクエストのコンテキスト
func (h *PrefectureHandler) Index(c *gin.Context) {
	items, err := h.masterDataService.ListPrefectures(c.Request.Context())
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, toPrefectureResponses(items))
}

// toPrefectureResponses は、都道府県の一覧をレスポンスへ変換します。
//
// 引数:
//   - items: 都道府県の一覧
//
// 戻り値:
//   - []response.PrefectureResponse: レスポンスの一覧。空・nilの入力は空スライス
func toPrefectureResponses(items []application.PrefectureItem) []response.PrefectureResponse {
	res := make([]response.PrefectureResponse, 0, len(items))
	for _, item := range items {
		res = append(res, toPrefectureResponse(item))
	}

	return res
}

func toPrefectureResponse(item application.PrefectureItem) response.PrefectureResponse {
	return response.PrefectureResponse{ID: item.ID, Name: item.Name}
}
