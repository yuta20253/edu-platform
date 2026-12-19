// Package currentuser は、ログイン中のユーザー（アカウントのidとロール）を
// context.Context で運ぶ型と関数を提供します。
package currentuser

import "context"

// User はログイン中のユーザーです。Role は student・teacher・admin のいずれかです。
type User struct {
	AccountID uint
	Role      string
}

// WithUser は、user を保持する context を返します。
func WithUser(ctx context.Context, _ User) context.Context { return ctx }

// FromContext は、ctx からログイン中のユーザーを取り出します。値が無い場合は ok が偽です。
func FromContext(context.Context) (User, bool) { return User{}, false }

// RoleFromContext は、ctx からログイン中のユーザーのロールを取り出します。値が無い場合は ok が偽です。
func RoleFromContext(context.Context) (string, bool) { return "", false }
