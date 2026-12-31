package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

// QuestionHandler は、問題のHandlerです。
type QuestionHandler struct {
	usecase *usecase.ListQuestionsUseCase
}

// NewQuestionHandler は QuestionHandler を返します。
func NewQuestionHandler(u *usecase.ListQuestionsUseCase) *QuestionHandler {
	return &QuestionHandler{usecase: u}
}

// ListQuestions は、ログイン中の生徒のタスクの単元の問題を返します。
//
// 概要:
// GET /api/v1/student/tasks/:task_id/units/:unit_id/questions
// ルートのパラメータ名は、id がタスク、unit_id が単元です。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 404: タスクが無い、または単元が紐づいていない
func (h *QuestionHandler) ListQuestions(c *gin.Context) {
	ctx := c.Request.Context()
	user, ok := currentuser.FromContext(ctx)
	if !ok {
		_ = c.Error(errUnauthenticated{})

		return
	}

	questionItems, err := h.usecase.Execute(ctx, dto.ListQuestionsQuery{
		UserID: user.AccountID,
		TaskID: parseID(c.Param("id")),
		UnitID: parseID(c.Param("unit_id")),
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewQuestionListResponse(questionItems))
}
