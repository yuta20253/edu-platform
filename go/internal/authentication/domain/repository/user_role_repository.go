package repository

import "context"

// UserRoleRepository は user_roles テーブルを読みます。
// 対象は student・teacher・admin のみで、guardian は found == false になります。
type UserRoleRepository interface {
	// FindByName は、ロール名からIDを返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - name: ロール名
	//
	// 戻り値:
	//   - uint: ID
	//   - bool: 該当が無ければ偽
	//   - error: 失敗の内容
	FindByName(ctx context.Context, name string) (id uint, found bool, err error)
	// FindByID は、IDからロール名を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - id: ロールの識別子
	//
	// 戻り値:
	//   - string: ロール名
	//   - bool: 該当が無ければ偽
	//   - error: 失敗の内容
	FindByID(ctx context.Context, id uint) (name string, found bool, err error)
}
