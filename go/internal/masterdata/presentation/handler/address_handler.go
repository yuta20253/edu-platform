package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/application"
	"github.com/yuta20253/edu-platform/go/internal/masterdata/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/masterdata/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
)

// AddressHandler は、住所検索のHandlerです。
type AddressHandler struct {
	masterDataService *application.Service
}

// NewAddressHandler は AddressHandler を返します。
func NewAddressHandler(masterDataService *application.Service) *AddressHandler {
	return &AddressHandler{masterDataService: masterDataService}
}

// Index は、都道府県・市区町村・町域で絞り込んだ住所の一覧を返します（GET /api/v1/addresses）。
//
// 概要:
// 結果は JSON 配列です。認証済みであることはMiddlewareが保証するため、操作者を取得しません。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 400: prefecture_id が未指定か空白のみ
//   - 422: クエリを読み取れない
func (h *AddressHandler) Index(c *gin.Context) {
	var req request.SearchAddressesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		_ = c.Error(toValidationError(err))

		return
	}

	// Rails現行との互換のため、必須チェックの失敗は422ではなく400にする
	if strings.TrimSpace(req.PrefectureID) == "" {
		_ = c.Error(request.NewPrefectureRequiredError())

		return
	}

	items, err := h.masterDataService.SearchAddresses(
		c.Request.Context(),
		application.SearchAddressesQuery{
			// 解釈できない値は0になり、どの行にも一致しない。422にしない
			PrefectureID: request.ParseID(req.PrefectureID),
			City:         req.City,
			Town:         req.Town,
		},
	)
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, toAddressResponses(items))
}

// toAddressResponses は、住所の一覧をレスポンスへ変換します。
//
// 引数:
//   - items: 住所の一覧
//
// 戻り値:
//   - []response.AddressResponse: レスポンスの一覧。空・nilの入力は空スライス
func toAddressResponses(items []application.AddressItem) []response.AddressResponse {
	res := make([]response.AddressResponse, 0, len(items))
	for _, item := range items {
		r := response.AddressResponse{
			ID:         item.ID,
			PostalCode: item.PostalCode,
			City:       item.City,
			Town:       item.Town,
		}
		if item.Prefecture != nil {
			p := toPrefectureResponse(*item.Prefecture)
			r.Prefecture = &p
		}
		res = append(res, r)
	}

	return res
}

// toValidationError は、バインドの失敗を422のバリデーションエラーへ変換します。
//
// 概要:
// クエリはいずれも文字列で受けるため、通常はバインドに失敗しません。
//
// 引数:
//   - err: バインドの失敗
//
// 戻り値:
//   - *apperror.ValidationError: 422のバリデーションエラー
func toValidationError(err error) *apperror.ValidationError {
	return apperror.NewValidation([]apperror.FieldError{{Message: err.Error()}})
}
