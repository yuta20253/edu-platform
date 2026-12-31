package repository

import "context"

// PasswordUpdateAttributes は、パスワード更新の対象ユーザーの、検証に使う属性です。
type PasswordUpdateAttributes struct {
	Name     string
	NameKana string
	// RoleName は、ロールが無い場合は nil です。
	RoleName         *string
	HighSchoolExists bool
	GradeExists      bool
	GradeID          *uint
	// SchoolClassGradeID は学級の学年です。学級が無い場合は nil です。
	SchoolClassGradeID *uint
	StudentNumber      *string
}

// PasswordUpdateAttributesRepository は、パスワード更新時の検証に使う属性を読みます。
type PasswordUpdateAttributesRepository interface {
	// FindPasswordUpdateAttributes は、パスワードの更新の検証に使う、アカウントの属性を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - accountID: アカウントの識別子
	//
	// 戻り値:
	//   - PasswordUpdateAttributes: アカウントの属性
	//   - error: 失敗の内容
	FindPasswordUpdateAttributes(ctx context.Context, accountID uint) (PasswordUpdateAttributes, error)
}
