// Package masterdata は、共通マスタ（都道府県・住所・高校・学年）を参照する master-data Context です。
// 他Contextへ、高校・学年・住所の実在確認や属性の取得に使う参照操作を公開します。
package masterdata

import (
	"context"
	"log/slog"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/application"
	"github.com/yuta20253/edu-platform/go/internal/masterdata/presentation"
	"github.com/yuta20253/edu-platform/go/internal/masterdata/presentation/handler"
)

// 他Contextへ渡す型です。application の型を再公開します。
type (
	// HighSchoolRef は、他Contextへ渡す高校の属性です。
	HighSchoolRef = application.HighSchoolRef
	// GradeRef は、他Contextへ渡す学年の属性です。表示名を含みます。
	GradeRef = application.GradeRef
	// AddressRef は、他Contextへ渡す住所の属性です。都道府県は識別子と名称を含みます。
	AddressRef = application.AddressRef
	// AddressCandidate は、他Contextへ渡す住所の候補です。都道府県の名称を含みます。
	AddressCandidate = application.AddressCandidate
	// PrefectureRef は、AddressCandidate に含まれる都道府県です。
	PrefectureRef = application.PrefectureRef
)

// Context は、master-data Context の依存関係と公開操作を持ちます。
type Context struct {
	svc               *application.Service
	prefectureHandler *handler.PrefectureHandler
	addressHandler    *handler.AddressHandler
	highSchoolHandler *handler.HighSchoolHandler
}

// NewContext は、master-data Context を組み立てます。
// logger は他Contextと同じ形で受け取りますが、本Contextはログを出さないため使いません。
func NewContext(db *gorm.DB, _ *slog.Logger) *Context {
	svc := application.NewService(db)

	return &Context{
		svc:               svc,
		prefectureHandler: handler.NewPrefectureHandler(svc),
		addressHandler:    handler.NewAddressHandler(svc),
		highSchoolHandler: handler.NewHighSchoolHandler(svc),
	}
}

// RegisterRoutes は、4つのエンドポイントを登録します。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 住所検索にのみ適用する認証ミドルウェア
func (c *Context) RegisterRoutes(rg *gin.RouterGroup, auth gin.HandlerFunc) {
	presentation.RegisterRoutes(rg, auth, c.prefectureHandler, c.addressHandler, c.highSchoolHandler)
}

// FindHighSchools は、識別子の集合に一致する高校の属性を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - ids: 高校の識別子の集合
//
// 戻り値:
//   - []HighSchoolRef: 高校の属性
//   - error: 失敗の内容
func (c *Context) FindHighSchools(ctx context.Context, ids []uint) ([]HighSchoolRef, error) {
	return c.svc.FindHighSchools(ctx, ids)
}

// FindGrades は、識別子の集合に一致する学年の属性を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - ids: 学年の識別子の集合
//
// 戻り値:
//   - []GradeRef: 学年の属性
//   - error: 失敗の内容
func (c *Context) FindGrades(ctx context.Context, ids []uint) ([]GradeRef, error) {
	return c.svc.FindGrades(ctx, ids)
}

// FindGradesByHighSchoolID は、指定された高校に属する学年を年次の昇順で返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - highSchoolID: 高校の識別子
//
// 戻り値:
//   - []GradeRef: 学年の属性
//   - error: 失敗の内容
func (c *Context) FindGradesByHighSchoolID(
	ctx context.Context,
	highSchoolID uint,
) ([]GradeRef, error) {
	return c.svc.FindGradesByHighSchoolID(ctx, highSchoolID)
}

// FindGradeIDsByYear は、指定された年次を持つ学年の識別子を返します。
//
// 概要:
// 学校で絞り込みません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - year: 年次
//
// 戻り値:
//   - []uint: 学年の識別子
//   - error: 失敗の内容
func (c *Context) FindGradeIDsByYear(ctx context.Context, year int) ([]uint, error) {
	return c.svc.FindGradeIDsByYear(ctx, year)
}

// FindAddresses は、識別子の集合に一致する住所の属性を返します。
//
// 概要:
// 論理削除済みも返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - ids: 住所の識別子の集合
//
// 戻り値:
//   - []AddressRef: 住所の属性
//   - error: 失敗の内容
func (c *Context) FindAddresses(ctx context.Context, ids []uint) ([]AddressRef, error) {
	return c.svc.FindAddresses(ctx, ids)
}

// SearchAddressCandidates は、都道府県・市区町村・町域で絞り込んだ住所の候補を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - prefectureID: 都道府県の識別子
//   - city: 市区町村の検索語
//   - town: 町域の検索語
//
// 戻り値:
//   - []AddressCandidate: 住所の候補
//   - error: 失敗の内容
func (c *Context) SearchAddressCandidates(
	ctx context.Context,
	prefectureID uint,
	city, town string,
) ([]AddressCandidate, error) {
	return c.svc.SearchAddressCandidates(ctx, prefectureID, city, town)
}
