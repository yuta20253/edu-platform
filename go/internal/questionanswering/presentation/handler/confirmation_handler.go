package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

const answeredQuestionIDsKey = "answered_question_ids"

// ConfirmationHandler は、解答確認のHandlerです。
type ConfirmationHandler struct {
	usecase *usecase.ShowConfirmationUseCase
}

// NewConfirmationHandler は ConfirmationHandler を返します。
func NewConfirmationHandler(u *usecase.ShowConfirmationUseCase) *ConfirmationHandler {
	return &ConfirmationHandler{usecase: u}
}

// ShowConfirmation は、ログイン中の生徒のタスクの単元の解答の状況を返します
// （GET /api/v1/student/tasks/:task_id/units/:unit_id/confirmation）。
// ルートのパラメータ名は、id がタスク、unit_id が単元です。
func (h *ConfirmationHandler) ShowConfirmation(c *gin.Context) {
	ctx := c.Request.Context()
	user, ok := currentuser.FromContext(ctx)
	if !ok {
		_ = c.Error(errUnauthenticated{})

		return
	}

	answered, err := answeredQuestionIDs(c)
	if err != nil {
		_ = c.Error(err)

		return
	}

	items, err := h.usecase.Execute(ctx, dto.ShowConfirmationQuery{
		UserID:              user.AccountID,
		TaskID:              parseID(c.Param("id")),
		UnitID:              parseID(c.Param("unit_id")),
		AnsweredQuestionIDs: answered,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewConfirmationResponse(items))
}

// answeredQuestionIDs は、カンマ区切りのクエリパラメータを読みます。0になる要素は捨てます。
func answeredQuestionIDs(c *gin.Context) (valueobject.QuestionIDSet, error) {
	raw, ok := c.GetQuery(answeredQuestionIDsKey)
	if !ok {
		for key := range c.Request.URL.Query() {
			if strings.HasPrefix(key, answeredQuestionIDsKey+"[") {
				return nil, errAnsweredQuestionIDsMissing{}
			}
		}
	}

	var ids []uint
	for element := range strings.SplitSeq(raw, ",") {
		if id := parseID(element); id != 0 {
			ids = append(ids, id)
		}
	}

	return valueobject.NewQuestionIDSet(ids), nil
}
