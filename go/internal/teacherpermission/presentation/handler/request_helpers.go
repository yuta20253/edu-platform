package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application/usecase"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
)

// currentUser は、current user を取り出します。
//
// 概要:
// 無い場合は401のエラーを登録します。
// 認証Middlewareが先に未認証を拒否するため、無いのはルートにMiddlewareを付け忘れた場合です。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// 戻り値:
//   - currentuser.User: current user
//   - bool: 取り出せなければ偽
func currentUser(c *gin.Context) (currentuser.User, bool) {
	user, ok := currentuser.FromContext(c.Request.Context())
	if !ok {
		_ = c.Error(unauthorizedError{})
	}

	return user, ok
}

// teacherIDParam は、パスの id を読みます。
//
// 概要:
// 1以上の整数でなければ、対象を特定できないため404のエラーを登録します。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// 戻り値:
//   - uint: 教員の識別子
//   - bool: 読めなければ偽
func teacherIDParam(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		_ = c.Error(usecase.ErrTargetTeacherNotFound)

		return 0, false
	}

	return uint(id), true
}

// perPage は、per_page を読みます。
//
// 概要:
// 1以上の整数でなければ既定値、上限を超えれば上限にします。
//
// 引数:
//   - raw: per_page の値
//
// 戻り値:
//   - int: 1ページの件数
func perPage(raw string) int {
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return defaultPerPage
	}

	return min(n, maxPerPage)
}
