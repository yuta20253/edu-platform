// Package handler は、task-management のHandlerを提供します。
package handler

import (
	"cmp"
	"context"
	"maps"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/pagination"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/response"
)

const defaultPerPage, maxPerPage = 5, 100

// TaskHandler は、生徒のタスクのHandlerです。
type TaskHandler struct {
	db           *gorm.DB
	taskStore    *application.TaskStore
	linkStore    *application.TaskUnitLinkStore
	policy       *application.TaskUnitRelationPolicy
	goals        application.GoalDirectory
	units        application.UnitDirectory
	startedUnits application.StartedUnitDirectory
}

// NewTaskHandler は TaskHandler を返します。
func NewTaskHandler(
	db *gorm.DB,
	taskStore *application.TaskStore,
	linkStore *application.TaskUnitLinkStore,
	policy *application.TaskUnitRelationPolicy,
	goals application.GoalDirectory,
	units application.UnitDirectory,
	startedUnits application.StartedUnitDirectory,
) *TaskHandler {
	return &TaskHandler{
		db: db, taskStore: taskStore, linkStore: linkStore, policy: policy,
		goals: goals, units: units, startedUnits: startedUnits,
	}
}

// ListTasks は、ログイン中の生徒のタスクの一覧を返します（GET /api/v1/student/tasks）。
//
// 概要:
// status・page・per_page が不正な場合は、エラーにせず既定の扱いにします。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
func (h *TaskHandler) ListTasks(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	var query request.ListTasksQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		_ = c.Error(err)

		return
	}
	var status *application.TaskStatus
	if parsed, err := application.ParseTaskStatus(query.Status); err == nil {
		status = &parsed
	}
	page := max(request.ParseCount(query.Page), 1)
	perPage := min(cmp.Or(request.ParseCount(query.PerPage), defaultPerPage), maxPerPage)

	ctx := c.Request.Context()
	tasks, total, err := h.taskStore.FindByUserID(ctx, user.AccountID, status, page, perPage)
	if err != nil {
		_ = c.Error(err)

		return
	}

	units, err := h.findUnits(ctx, tasks)
	if err != nil {
		_ = c.Error(err)

		return
	}

	meta := pagination.NewMeta(page, perPage, total)
	if total == 0 {
		// 共通の Meta は0件を1ページとするが、この一覧は0ページにする
		meta.TotalPages = 0
	}

	c.JSON(http.StatusOK, response.NewTaskListResponse(tasks, units, meta))
}

// ShowTask は、タスクを返します（GET /api/v1/student/tasks/:id）。
//
// 概要:
// 単元ごとに、学習を開始したかを含めます。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 404: タスクが無いか、他のユーザーのものである
func (h *TaskHandler) ShowTask(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	id := request.ParseID(c.Param("id"))
	task, err := h.taskStore.FindByIDAndUserID(ctx, id, user.AccountID)
	if err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	units, err := h.units.FindUnitsWithSubjectsByIDs(ctx, task.UnitIDs)
	if err != nil {
		_ = c.Error(err)

		return
	}

	started, err := h.startedUnits.FindStartedUnitIDsByTaskID(ctx, id, user.AccountID)
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewTaskDetailResponse(*task, units, started))
}

// findUnits は、tasks のすべての単元の情報を、1回の呼び出しで取得します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - tasks: タスクの一覧
//
// 戻り値:
//   - []application.UnitRef: 単元の情報
//   - error: 失敗の内容
func (h *TaskHandler) findUnits(
	ctx context.Context, tasks []application.TaskWithUnits,
) ([]application.UnitRef, error) {
	ids := application.UnitIDSet{}
	for _, t := range tasks {
		maps.Copy(ids, t.UnitIDs)
	}

	return h.units.FindUnitsByIDs(ctx, ids)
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
		_ = c.Error(errUnauthenticated{})
	}

	return user, ok
}
