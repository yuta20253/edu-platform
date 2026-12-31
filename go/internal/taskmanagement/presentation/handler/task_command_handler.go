package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/presentation/response"
)

// CreateTask は、タスクと単元の紐づけを作成します（POST /api/v1/student/tasks）。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 400: task が無いか、本文の形式が正しくない
//   - 401: current user が無い
//   - 422: 入力の検証に失敗した
func (h *TaskHandler) CreateTask(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	var req request.CreateTaskRequest
	err := bindJSON(c, &req)
	if err == nil && req.Task == nil {
		err = errMissingTask
	}
	if err != nil {
		_ = c.Error(err)

		return
	}

	if err = h.create(c.Request.Context(), user.AccountID, req.Task); err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusCreated, response.MessageResponse{Message: "タスクが作成されました。"})
}

// UpdateTask は、タスクを更新します（PATCH /api/v1/student/tasks/:id）。
//
// 概要:
// 存在しないタスクは、本文が不正でも404にします。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 400: task が無いか、本文の形式が正しくない
//   - 401: current user が無い
//   - 404: タスクが無いか、他のユーザーのものである
//   - 422: 入力の検証に失敗した
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	id := request.ParseID(c.Param("id"))
	found, err := h.taskStore.FindByIDAndUserID(ctx, id, user.AccountID)
	if err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	var req request.UpdateTaskRequest
	err = bindJSON(c, &req)
	if err == nil && req.Task == nil {
		err = errMissingTask
	}
	if err != nil {
		_ = c.Error(err)

		return
	}

	if err = h.update(ctx, user.AccountID, found.Task, req.Task); err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.MessageResponse{Message: "タスクが更新されました。"})
}

// create は、入力をすべて検証してから、タスクと紐づけを作成します。
//
// 概要:
// 作成は1つのトランザクションで行います。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - body: 作成の入力
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - *ValidationError: 入力の検証に失敗した
func (h *TaskHandler) create(
	ctx context.Context, userID uint, body *request.CreateTaskBody,
) error {
	task := &application.Task{UserID: userID, Status: application.TaskStatusNotStarted}
	var failures []error

	goalID, owned, err := h.checkGoalOwner(ctx, body.GoalID.Ptr(), userID, &failures)
	if err != nil {
		return err
	}
	task.GoalID = goalID

	unitIDs, err := h.checkUnits(ctx, body.UnitIDs, &failures)
	if err != nil {
		return err
	}
	input := taskInput{body.Title, body.Content, body.Priority, body.DueDate, body.Memo}
	failures = append(failures, input.apply(task)...)
	if owned {
		if err = h.checkGoalDueDate(ctx, task, userID, &failures); err != nil {
			return err
		}
	}
	if err = validationError(failures, createOrder); err != nil {
		return err
	}

	return h.inTx(ctx, "タスクの作成処理に失敗しました", func(ctx context.Context) error {
		if err := h.taskStore.Create(ctx, task); err != nil {
			return err
		}

		return h.linkStore.Add(ctx, task.ID, unitIDs)
	})
}

// update は、入力をすべて検証してから、タスクと紐づけを更新します。
//
// 概要:
// 更新は1つのトランザクションで行います。unit_ids が渡されていない場合、紐づけは変更しません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - task: 更新するタスク
//   - body: 更新の入力
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - *ValidationError: 入力の検証に失敗した
func (h *TaskHandler) update(
	ctx context.Context, userID uint, task *application.Task, body *request.UpdateTaskBody,
) error {
	var failures []error
	var add, remove application.UnitIDSet
	if body.UnitIDs != nil && body.UnitIDs.Provided() {
		var err error
		add, remove, err = h.decideUnits(ctx, task.ID, userID, *body.UnitIDs, &failures)
		if err != nil {
			return err
		}
	}

	input := taskInput{body.Title, body.Content, body.Priority, body.DueDate, body.Memo}
	failures = append(failures, input.apply(task)...)
	if err := h.checkGoalDueDate(ctx, task, userID, &failures); err != nil {
		return err
	}
	if err := validationError(failures, updateOrder); err != nil {
		return err
	}

	return h.inTx(ctx, "タスクの更新処理に失敗しました", func(ctx context.Context) error {
		if err := h.taskStore.Update(ctx, task); err != nil {
			return err
		}
		if err := h.linkStore.Remove(ctx, task.ID, remove); err != nil {
			return err
		}

		return h.linkStore.Add(ctx, task.ID, add)
	})
}
