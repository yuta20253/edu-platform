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
// 存在しない目標は、本文が不正でも404にします。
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

	if err = apply(goal, body.Title, body.Description, body.DueDate); err != nil {
		_ = c.Error(err)

		return
	}

	if err = h.goalStore.Update(ctx, goal); err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, goal.ID)
}

// DeleteGoal は、目標を論理削除します（DELETE /api/v1/student/goals/:id）。
// 判定から削除までの間にタスクの状態が変わらないように、目標とタスクの行をロックします。
func (h *GoalHandler) DeleteGoal(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	id := request.ParseID(c.Param("id"))
	if err := h.deleteInTx(c.Request.Context(), id, user.AccountID); err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	c.Status(http.StatusNoContent)
}

// deleteInTx は、削除の可否の判定と削除を1つのトランザクションで行います。
// トランザクションの開始・コミットの失敗は文言を付けて返し、内側の失敗はそのまま返します。
func (h *GoalHandler) deleteInTx(ctx context.Context, id, userID uint) error {
	var inner error
	err := gormtx.RunInTx(ctx, h.db, func(ctx context.Context, _ *gorm.DB) error {
		inner = h.deleteLocked(ctx, id, userID)

		return inner
	})
	if err != nil && inner == nil {
		return fmt.Errorf("目標の削除のトランザクションに失敗しました: %w", err)
	}

	return err
}

// deleteLocked は、目標とタスクの行をロックして、削除できる場合に削除します。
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
