// Package currentuser はログイン中のユーザー（アカウントのidとロール）を
// context.Context で運ぶ型と関数を提供します。
package currentuser

import "context"

// User はログイン中のユーザーです。Role は student・teacher・admin のいずれかです。
type User struct {
	AccountID uint
	Role      string
}

// ctxKey は context.Context のキーの型です。非公開にして、他のパッケージと衝突させません。
type ctxKey struct{}

// WithUser は user を保持する context を返します。
func WithUser(ctx context.Context, user User) context.Context {
	return context.WithValue(ctx, ctxKey{}, user)
}

// FromContext は ctx からログイン中のユーザーを取り出します。値が無い場合は ok == false です。
func FromContext(ctx context.Context) (User, bool) {
	user, ok := ctx.Value(ctxKey{}).(User)

	return user, ok
}

// RoleFromContext は ctx からログイン中のユーザーのロールを取り出します。
// 値が無い場合は ok == false です。
func RoleFromContext(ctx context.Context) (string, bool) {
	user, ok := FromContext(ctx)
	if !ok {
		return "", false
	}

	return user.Role, true
}
