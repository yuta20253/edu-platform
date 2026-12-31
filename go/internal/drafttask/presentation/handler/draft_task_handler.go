// Package handler は、draft-task のHandlerを提供します。
package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// DraftTaskHandler は、生徒の下書きタスクのHandlerです。
type DraftTaskHandler struct {
	db        *gorm.DB
	store     *application.DraftTaskStore
	unitStore *application.DraftTaskUnitStore
	goals     application.GoalDirectory
	units     application.UnitDirectory
}

// NewDraftTaskHandler は DraftTaskHandler を返します。
func NewDraftTaskHandler(
	db *gorm.DB,
	store *application.DraftTaskStore,
	unitStore *application.DraftTaskUnitStore,
	goals application.GoalDirectory,
	units application.UnitDirectory,
) *DraftTaskHandler {
	return &DraftTaskHandler{
		db: db, store: store, unitStore: unitStore, goals: goals, units: units,
	}
}

// ShowDraftTask は、下書きタスクを単元の情報と合わせて返します（GET /api/v1/student/draft_tasks/:id）。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 404: 下書きタスクが無いか、他のユーザーのものである
func (h *DraftTaskHandler) ShowDraftTask(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	draftTask, err := h.store.FindByIDAndUserID(ctx, request.ParseID(c.Param("id")), user.AccountID)
	if err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	unitIDs, err := h.unitStore.FindUnitIDsByDraftTaskID(ctx, draftTask.ID)
	if err != nil {
		_ = c.Error(err)

		return
	}
	units, err := h.units.FindUnitsByIDs(ctx, unitIDs)
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewDraftTaskResponse(*draftTask, units))
}

// CreateDraftTask は、下書きタスクを作成して識別子を返します（POST /api/v1/student/draft_tasks）。
//
// 概要:
// 下書きタスクと単元の関連付けを、1つのトランザクションで作成します。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 400: draft_task が無いか、本文の形式が正しくない
//   - 401: current user が無い
//   - 422: 入力の検証に失敗した
func (h *DraftTaskHandler) CreateDraftTask(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	body, err := readBody(c)
	if err != nil {
		_ = c.Error(err)

		return
	}

	ctx := c.Request.Context()
	draftTask, err := h.buildDraftTask(ctx, user.AccountID, body)
	if err != nil {
		_ = c.Error(err)

		return
	}

	err = gormtx.RunInTx(ctx, h.db, func(ctx context.Context, _ *gorm.DB) error {
		if createErr := h.store.Create(ctx, draftTask); createErr != nil {
			return createErr
		}

		return h.unitStore.Add(ctx, draftTask.ID, body.UnitIDs)
	})
	if err != nil {
		_ = c.Error(fmt.Errorf("下書きタスクの作成処理に失敗しました: %w", err))

		return
	}

	c.JSON(http.StatusCreated, draftTask.ID)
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
