package currentuser_test

import (
	"context"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

// otherKey は、別のパッケージが使うかもしれない文字列のキーを表します。
type otherKey string

func TestCurrentUser(t *testing.T) {
	t.Run("WithUserの値がFromContext・RoleFromContextで読める", func(t *testing.T) {
		ctx := currentuser.WithUser(context.Background(), currentuser.User{AccountID: 7, Role: "teacher"})

		user, ok := currentuser.FromContext(ctx)
		if !ok || user != (currentuser.User{AccountID: 7, Role: "teacher"}) {
			t.Errorf("FromContext() = (%+v, %v), want ({7 teacher}, true)", user, ok)
		}

		role, ok := currentuser.RoleFromContext(ctx)
		if !ok || role != "teacher" {
			t.Errorf("RoleFromContext() = (%q, %v), want (teacher, true)", role, ok)
		}
	})

	t.Run("値が無いcontextではokが偽", func(t *testing.T) {
		// 他のパッケージが同じ文字列をキーにしても、currentuserの値としては読まれない
		ctx := context.WithValue(context.Background(), otherKey("currentuser"),
			currentuser.User{AccountID: 1, Role: "admin"})

		for name, c := range map[string]context.Context{
			"空のcontext":        context.Background(),
			"別のキーだけがあるcontext": ctx,
		} {
			if user, ok := currentuser.FromContext(c); ok || user != (currentuser.User{}) {
				t.Errorf("%s: FromContext() = (%+v, %v), want (ゼロ値, false)", name, user, ok)
			}
			if role, ok := currentuser.RoleFromContext(c); ok || role != "" {
				t.Errorf("%s: RoleFromContext() = (%q, %v), want (空, false)", name, role, ok)
			}
		}
	})
}
