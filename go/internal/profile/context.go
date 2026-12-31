// Package profile は、プロフィール（氏名・氏名カナ・住所・個人情報）を管理する profile Context です。
// ログイン中のユーザー自身のプロフィールの更新と、他Contextへ公開するプロフィール概要の参照を提供します。
package profile

import (
	"context"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/profile/application"
	"github.com/yuta20253/edu-platform/go/internal/profile/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/profile/presentation"
	"github.com/yuta20253/edu-platform/go/internal/profile/presentation/handler"
)

// 他Contextと cmd/server が使う型です。application の型を再公開します。
type (
	// ProfileSummary は、他Contextへ渡すプロフィール概要です。
	ProfileSummary = application.ProfileSummary
	// AddressView は、住所の参照結果です。
	AddressView = application.AddressView
	// CurrentUserReader は、ログイン・GET /api/v1/me と同じ形のユーザー情報一式を参照します。
	CurrentUserReader = application.CurrentUserReader
	// CurrentUserView は、ユーザー情報一式です。
	CurrentUserView = application.CurrentUserView
	// PersonalInfoView は、CurrentUserView に含まれる個人情報です。
	PersonalInfoView = application.PersonalInfoView
	// TeacherPermissionView は、CurrentUserView に含まれる教員の権限設定です。
	TeacherPermissionView = application.TeacherPermissionView
	// UserRoleView は、CurrentUserView に含まれるロールです。
	UserRoleView = application.UserRoleView
	// HighSchoolView は、CurrentUserView に含まれる所属高校です。
	HighSchoolView = application.HighSchoolView
	// GradeView は、CurrentUserView に含まれる学年です。
	GradeView = application.GradeView
)

// Context は、profile Context の依存関係と公開操作を持ちます。
type Context struct {
	handler          *handler.ProfileHandler
	accountStore     *application.ProfileAccountStore
	infoStore        *application.PersonalInfoStore
	addressDirectory application.AddressDirectory
}

// NewContext は、profile Context を組み立てます。
// currentUserReader は、更新後のユーザー情報一式の取得に使います。
func NewContext(
	db *gorm.DB,
	masterDataContext *masterdata.Context,
	currentUserReader CurrentUserReader,
) *Context {
	accounts := application.NewProfileAccountStore(db)
	infos := application.NewPersonalInfoStore(db)
	addresses := contextadapter.NewAddressDirectory(masterDataContext)

	return &Context{
		handler:          handler.NewProfileHandler(db, accounts, infos, addresses, currentUserReader),
		accountStore:     accounts,
		infoStore:        infos,
		addressDirectory: addresses,
	}
}

// RegisterRoutes は、PATCH /api/v1/profile を登録します。
//
// 引数:
//   - rg: /api/v1のグループ
//   - auth: 認証ミドルウェア
func (c *Context) RegisterRoutes(rg *gin.RouterGroup, auth gin.HandlerFunc) {
	presentation.RegisterRoutes(rg, auth, c.handler)
}

// FindProfileSummary は、ユーザーのプロフィールの概要を返します。
//
// 概要:
// 氏名・氏名カナ・個人情報・住所と、プロフィールの登録が完了しているかを返します。
// 認可は行いません。呼び出し元が認証済みのユーザーの userID を渡します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: ユーザーの識別子
//
// 戻り値:
//   - ProfileSummary: プロフィールの概要
//   - error: 失敗の内容
//
// エラー:
//   - gorm.ErrRecordNotFound を含むエラー: ユーザーが存在しない
func (c *Context) FindProfileSummary(ctx context.Context, userID uint) (ProfileSummary, error) {
	return application.FindProfileSummary(
		ctx, c.accountStore, c.infoStore, c.addressDirectory, userID,
	)
}
