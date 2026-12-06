package repository

import "context"

// UserRoleRepository は user_roles テーブルを読みます。
// 対象は student・teacher・admin のみで、guardian は found == false になります。
type UserRoleRepository interface {
	// FindByName はロール名からIDを返します。
	FindByName(ctx context.Context, name string) (id uint, found bool, err error)
	// FindByID はIDからロール名を返します。
	FindByID(ctx context.Context, id uint) (name string, found bool, err error)
}
