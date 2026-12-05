// Package presentation は、master-data Context のルーティングを提供します。
package presentation

import (
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/presentation/handler"
)

// RegisterRoutes は、master-data Context の4つのエンドポイントを rg（/api/v1のグループ）へ登録します。
// 都道府県一覧・高校検索・学年一覧は認証を通さず、住所検索のみ auth を適用します。
// いずれもロールを問わないため、認可ミドルウェアは適用しません。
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
