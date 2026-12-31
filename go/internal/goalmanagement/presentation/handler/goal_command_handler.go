package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// CreateGoal は、目標を作成して識別子を返します（POST /api/v1/student/goals）。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 400: goal が無いか、本文の形式が正しくない
//   - 401: current user が無い
//   - 422: 入力の検証に失敗した
func (h *GoalHandler) CreateGoal(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	var req request.CreateGoalRequest
	if err := bindJSON(c, &req); err != nil {
		_ = c.Error(err)

		return
	}
	body, ok := req.Body()
	if !ok {
		_ = c.Error(errMissingGoal)

		return
	}

	goal := &application.Goal{UserID: user.AccountID, Status: application.GoalStatusNotStarted}
	if err := apply(goal, body.Title, body.Description, body.DueDate); err != nil {
		_ = c.Error(err)

		return
	}

	if err := h.goalStore.Create(c.Request.Context(), goal); err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusCreated, goal.ID)
}

// UpdateGoal は、目標を更新して識別子を返します（PATCH /api/v1/student/goals/:id）。
//
// 概要:
// 存在しない目標は、本文が不正でも404にします。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 400: goal が無いか、本文の形式が正しくない
//   - 401: current user が無い
//   - 404: 目標が無いか、他のユーザーのものである
//   - 422: 入力の検証に失敗した
func (h *GoalHandler) UpdateGoal(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	id := request.ParseID(c.Param("id"))
	goal, err := h.goalStore.FindSummaryByIDAndUserID(ctx, id, user.AccountID)
	if err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	var req request.UpdateGoalRequest
	if err = bindJSON(c, &req); err != nil {
		_ = c.Error(err)

		return
	}
	body, ok := req.Body()
	if !ok {
		_ = c.Error(errMissingGoal)

		return
	}

	before := *goal
	if err = apply(goal, body.Title, body.Description, body.DueDate); err != nil {
		_ = c.Error(err)

		return
	}

	// 内容が変わらない場合は書き込まず、updated_at を進めない
	if !sameInput(before, *goal) {
		if err = h.goalStore.Update(ctx, goal); err != nil {
			_ = c.Error(err)

			return
		}
	}

	c.JSON(http.StatusOK, goal.ID)
}

// DeleteGoal は、目標を論理削除します（DELETE /api/v1/student/goals/:id）。
//
// 概要:
// 判定から削除までの間にタスクの状態が変わらないように、目標とタスクの行をロックします。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 404: 目標が無いか、他のユーザーのものである
//   - 422: 未着手でないタスクがある
func (h *GoalHandler) DeleteGoal(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	id := request.ParseID(c.Param("id"))
	err := gormtx.RunInTx(c.Request.Context(), h.db,
		func(ctx context.Context, _ *gorm.DB) error {
			return h.deleteLocked(ctx, id, user.AccountID)
		})
	if err != nil {
		_ = c.Error(toAppError(fmt.Errorf("目標の削除処理に失敗しました: %w", err)))

		return
	}

	c.Status(http.StatusNoContent)
}

// deleteLocked は、目標とタスクの行をロックして、削除できる場合に削除します。
//
// 引数:
//   - ctx: トランザクションを持つコンテキスト
//   - id: 目標の識別子
//   - userID: 利用者の識別子
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - ErrGoalNotFound: 目標が無い
//   - ErrGoalHasActiveTasks: 未着手でないタスクがある
func (h *GoalHandler) deleteLocked(ctx context.Context, id, userID uint) error {
	goal, err := h.goalStore.FindByIDAndUserIDForUpdate(ctx, id, userID)
	if err != nil {
		return err
	}

	statuses, err := h.taskDirectory.FindTaskStatusesByGoalID(ctx, goal.ID, true)
	if err != nil {
		return err
	}
	if err = goal.CanDelete(statuses); err != nil {
		return err
	}

	return h.goalStore.SoftDelete(ctx, goal.ID)
}
