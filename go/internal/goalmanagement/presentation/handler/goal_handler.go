// Package handler は、goal-management のHandlerを提供します。
package handler

import (
	"context"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/pagination"
)

const (
	defaultPerPage = 5
	maxPerPage     = 100
)

// GoalHandler は、生徒の目標のHandlerです。
type GoalHandler struct {
	db            *gorm.DB
	goalStore     *application.GoalStore
	taskDirectory application.TaskDirectory
	unitDirectory application.UnitDirectory
}

// NewGoalHandler は GoalHandler を返します。
func NewGoalHandler(
	db *gorm.DB,
	goalStore *application.GoalStore,
	taskDirectory application.TaskDirectory,
	unitDirectory application.UnitDirectory,
) *GoalHandler {
	return &GoalHandler{
		db: db, goalStore: goalStore,
		taskDirectory: taskDirectory, unitDirectory: unitDirectory,
	}
}

// ListGoals は、ログイン中の生徒の目標の一覧を返します（GET /api/v1/student/goals）。
//
// 概要:
// page・per_page が不正な場合は、エラーにせず既定値で処理します。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
func (h *GoalHandler) ListGoals(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	page := max(request.ParseCount(c.Query("page")), 1)
	perPage := request.ParseCount(c.Query("per_page"))
	if perPage == 0 {
		perPage = defaultPerPage
	}
	perPage = min(perPage, maxPerPage)

	ctx := c.Request.Context()
	goals, total, err := h.goalStore.FindByUserID(ctx, user.AccountID, page, perPage)
	if err != nil {
		_ = c.Error(err)

		return
	}

	units, err := h.findUnits(ctx, goals)
	if err != nil {
		_ = c.Error(err)

		return
	}

	meta := pagination.NewMeta(page, perPage, total)
	if total == 0 {
		// 共通の Meta は0件を1ページとするが、この一覧は0ページにする
		meta.TotalPages = 0
	}

	c.JSON(http.StatusOK, response.NewGoalListResponse(goals, units, meta))
}

// ShowGoal は、目標と紐づくタスクを返します（GET /api/v1/student/goals/:id）。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 404: 目標が無いか、他のユーザーのものである
func (h *GoalHandler) ShowGoal(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	goal, err := h.goalStore.FindByIDAndUserID(ctx, request.ParseID(c.Param("id")), user.AccountID)
	if err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	units, err := h.findUnits(ctx, []application.GoalWithTasks{*goal})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewGoalResponse(*goal, units))
}

// findUnits は、goals のすべてのタスクの単元の情報を、1回の呼び出しで取得します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - goals: 目標の一覧
//
// 戻り値:
//   - []application.UnitRef: 単元の情報
//   - error: 失敗の内容
func (h *GoalHandler) findUnits(
	ctx context.Context, goals []application.GoalWithTasks,
) ([]application.UnitRef, error) {
	ids := []uint{}
	for _, g := range goals {
		for _, t := range g.Tasks {
			ids = append(ids, t.UnitIDs...)
		}
	}
	slices.Sort(ids)

	return h.unitDirectory.FindUnitsByIDs(ctx, slices.Compact(ids))
}

// currentUser は、current user を取り出します。
//
// 概要:
// 無い場合は401のエラーを c に登録し、ok を偽にします。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// 戻り値:
//   - currentuser.User: current user
//   - bool: 取り出せたら真
func currentUser(c *gin.Context) (currentuser.User, bool) {
	user, ok := currentuser.FromContext(c.Request.Context())
	if !ok {
		_ = c.Error(errUnauthenticated)
	}

	return user, ok
}
