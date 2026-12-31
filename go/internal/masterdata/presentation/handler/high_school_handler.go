package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/application"
	"github.com/yuta20253/edu-platform/go/internal/masterdata/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/masterdata/presentation/response"
)

// HighSchoolHandler は、高校検索と学年一覧のHandlerです。
type HighSchoolHandler struct {
	masterDataService *application.Service
}

// NewHighSchoolHandler は HighSchoolHandler を返します。
func NewHighSchoolHandler(masterDataService *application.Service) *HighSchoolHandler {
	return &HighSchoolHandler{masterDataService: masterDataService}
}

// Index は、都道府県とキーワードで絞り込んだ高校の一覧を返します（GET /api/v1/high_schools）。
//
// 概要:
// 結果は JSON 配列です。prefecture_id が未指定・空文字・空白のみでも400にせず、
// nil のまま検索します（結果は0件になる）。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 422: クエリを読み取れない
func (h *HighSchoolHandler) Index(c *gin.Context) {
	var req request.SearchHighSchoolsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		_ = c.Error(toValidationError(err))

		return
	}

	var prefectureID *uint
	if strings.TrimSpace(req.PrefectureID) != "" {
		// 解釈できない値は0になり、どの行にも一致しない。422にしない
		id := request.ParseID(req.PrefectureID)
		prefectureID = &id
	}

	items, err := h.masterDataService.SearchHighSchools(
		c.Request.Context(),
		application.SearchHighSchoolsQuery{PrefectureID: prefectureID, Keyword: req.Keyword},
	)
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, toHighSchoolResponses(items))
}

// ListGrades は、指定された高校の学年の一覧を返します（GET /api/v1/high_schools/:id/grades）。
//
// 概要:
// 結果は年次の昇順の JSON 配列です。高校の実在を確認せず、422にも404にもしません。
//
// 引数:
//   - c: リクエストのコンテキスト
func (h *HighSchoolHandler) ListGrades(c *gin.Context) {
	items, err := h.masterDataService.ListGradesByHighSchool(
		c.Request.Context(),
		request.ParseID(c.Param("id")),
	)
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, toGradeResponses(items))
}

// toHighSchoolResponses は、高校の一覧をレスポンスへ変換します。
//
// 引数:
//   - items: 高校の一覧
//
// 戻り値:
//   - []response.HighSchoolResponse: レスポンスの一覧。空・nilの入力は空スライス
func toHighSchoolResponses(items []application.HighSchoolItem) []response.HighSchoolResponse {
	res := make([]response.HighSchoolResponse, 0, len(items))
	for _, item := range items {
		res = append(res, response.HighSchoolResponse{
			ID:         item.ID,
			Name:       item.Name,
			CSVManaged: item.CSVManaged,
		})
	}

	return res
}

// toGradeResponses は、学年の一覧をレスポンスへ変換します。
//
// 引数:
//   - items: 学年の一覧
//
// 戻り値:
//   - []response.GradeResponse: レスポンスの一覧。空・nilの入力は空スライス
func toGradeResponses(items []application.GradeItem) []response.GradeResponse {
	res := make([]response.GradeResponse, 0, len(items))
	for _, item := range items {
		res = append(res, response.GradeResponse{
			ID:          item.ID,
			Year:        item.Year,
			DisplayName: item.DisplayName,
		})
	}

	return res
}
