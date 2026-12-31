// Package presentation は、master-data Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/presentation/handler"
)

// RegisterRoutes は、master-data Context の4つのエンドポイントを登録します。
//
// 概要:
// 都道府県一覧・高校検索・学年一覧は認証を通さず、住所検索のみ auth を適用します。
// いずれもロールを問わないため、認可ミドルウェアは適用しません。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証ミドルウェア
//   - prefectureHandler: 都道府県のHandler
//   - addressHandler: 住所のHandler
//   - highSchoolHandler: 高校と学年のHandler
func RegisterRoutes(
	rg *gin.RouterGroup,
	auth gin.HandlerFunc,
	prefectureHandler *handler.PrefectureHandler,
	addressHandler *handler.AddressHandler,
	highSchoolHandler *handler.HighSchoolHandler,
) {
	public := rg.Group("")
	{
		public.GET("/prefectures", prefectureHandler.Index)
		public.GET("/high_schools", highSchoolHandler.Index)
		public.GET("/high_schools/:id/grades", highSchoolHandler.ListGrades)
	}

	authenticated := rg.Group("")
	authenticated.Use(auth)
	{
		authenticated.GET("/addresses", addressHandler.Index)
	}
}
