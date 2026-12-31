package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

// SubmissionHandler は、タスクの提出のHandlerです。
type SubmissionHandler struct {
	usecase *usecase.SubmitTaskUseCase
}

// NewSubmissionHandler は SubmissionHandler を返します。
func NewSubmissionHandler(u *usecase.SubmitTaskUseCase) *SubmissionHandler {
	return &SubmissionHandler{usecase: u}
}

// UpdateSubmission は、ログイン中の生徒のタスクを提出します（PATCH /api/v1/student/tasks/:task_id/submission）。
//
// 概要:
// リクエストボディは読みません。
// ルートのパラメータ名は、id がタスクです。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 404: タスクか目標が無い
func (h *SubmissionHandler) UpdateSubmission(c *gin.Context) {
	ctx := c.Request.Context()
	user, ok := currentuser.FromContext(ctx)
	if !ok {
		_ = c.Error(errUnauthenticated{})

		return
	}

	result, err := h.usecase.Execute(ctx, dto.SubmitTaskCommand{
		UserID: user.AccountID,
		TaskID: parseID(c.Param("id")),
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewSubmissionResponse(result))
}
