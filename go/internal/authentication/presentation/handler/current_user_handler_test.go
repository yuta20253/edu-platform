package handler_test

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application/usecase"
	domainerrors "github.com/yuta20253/edu-platform/go/internal/authentication/domain/errors"
	"github.com/yuta20253/edu-platform/go/internal/authentication/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/authentication/presentation/handler"
)

// currentUserEnv は、CurrentUserHandler とその依存の偽物、ルーターです。
type currentUserEnv struct {
	router   *gin.Engine
	accounts *fakeAccountRepo
	roles    *fakeRoleRepo
}

// newCurrentUserEnv は、アカウント7（教員）の情報を返すルーターを用意します。
// /api/v1/me が認証済み、/unauthenticated/me が認証Middlewareを通らない状態です。
func newCurrentUserEnv(t *testing.T) *currentUserEnv {
	t.Helper()

	env := &currentUserEnv{
		accounts: &fakeAccountRepo{account: newTeacherAccount(t)},
		roles:    &fakeRoleRepo{names: map[uint]string{teacherRoleID: valueobject.RoleNameTeacher}},
	}

	h := handler.NewCurrentUserHandler(usecase.NewGetCurrentUserUseCase(
		env.accounts, env.roles, newAssembler(),
	))

	env.router = newTestEngine()
	env.router.GET(currentUserPath, asUser(7, valueobject.RoleNameTeacher), h.GetCurrentUser)
	env.router.GET(unauthCurrentPath, h.GetCurrentUser)

	return env
}

func TestCurrentUserHandler_GetCurrentUser(t *testing.T) {
	t.Run("認証済みで200", testGetCurrentUserSuccess)
	t.Run("currentuserが無いと401でUseCaseを呼ばない", testGetCurrentUserWithoutCurrentUser)
	t.Run("UseCaseがUnauthorizedErrorなら401", testGetCurrentUserUnauthorized)
	t.Run("UseCaseのその他のエラーは500", testGetCurrentUserInternalError)
}

// 認証済みで200
func testGetCurrentUserSuccess(t *testing.T) {
	env := newCurrentUserEnv(t)

	w := do(env.router, http.MethodGet, currentUserPath, "")

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}

	body := decode(t, w)
	if len(body) != 1 {
		t.Errorf("レスポンスのキー = %v, want user だけ", body)
	}

	user, _ := body["user"].(map[string]any)
	role, _ := user["user_role"].(map[string]any)
	if user["id"] != float64(7) || user["email"] != "taro@example.com" || user["name"] != "山田太郎" ||
		role["name"] != valueobject.RoleNameTeacher {
		t.Errorf("user = %v, want アカウント7の教員の情報", user)
	}
}

// currentuserが無いと401でUseCaseを呼ばない
func testGetCurrentUserWithoutCurrentUser(t *testing.T) {
	env := newCurrentUserEnv(t)

	w := do(env.router, http.MethodGet, unauthCurrentPath, "")

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401（%s）", w.Code, w.Body.String())
	}
	if got := errorMessages(t, w); !reflect.DeepEqual(got, []string{unauthenticatedMsg}) {
		t.Errorf("errors = %v, want [%s]", got, unauthenticatedMsg)
	}
	if env.accounts.findByIDCalls != 0 {
		t.Errorf("FindByID() = %d回, want 0回（GetCurrentUserUseCaseを呼ばない）", env.accounts.findByIDCalls)
	}
}

// UseCaseがUnauthorizedErrorなら401
func testGetCurrentUserUnauthorized(t *testing.T) {
	tests := []struct {
		name  string
		setup func(env *currentUserEnv)
	}{
		{"アカウントが不存在・退会済み", func(env *currentUserEnv) {
			env.accounts.findErr = domainerrors.ErrAccountNotFound
		}},
		{"guardianロール", func(env *currentUserEnv) { env.roles.names = map[uint]string{} }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := newCurrentUserEnv(t)
			tt.setup(env)

			w := do(env.router, http.MethodGet, currentUserPath, "")

			if w.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401（%s）", w.Code, w.Body.String())
			}
			if got := errorMessages(t, w); !reflect.DeepEqual(got, []string{unauthenticatedMsg}) {
				t.Errorf("errors = %v, want [%s]", got, unauthenticatedMsg)
			}
		})
	}
}

// UseCaseのその他のエラーは500
func testGetCurrentUserInternalError(t *testing.T) {
	env := newCurrentUserEnv(t)
	env.accounts.findErr = errors.New("db down")

	w := do(env.router, http.MethodGet, currentUserPath, "")

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500（%s）", w.Code, w.Body.String())
	}
}
