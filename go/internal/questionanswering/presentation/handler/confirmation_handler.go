package handler

import (
	"net/http"
	"net/url"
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

	// クエリの不備は、対象が無い場合の404より後に返すため、UseCaseへ渡します。
	answered, inputErr := answeredQuestionIDs(c.Request.URL.RawQuery)
	items, err := h.usecase.Execute(ctx, dto.ShowConfirmationQuery{
		UserID:              user.AccountID,
		TaskID:              parseID(c.Param("id")),
		UnitID:              parseID(c.Param("unit_id")),
		AnsweredQuestionIDs: answered,
		InputError:          inputErr,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewConfirmationResponse(items))
}

// answeredQuestionIDs は、カンマ区切りのクエリパラメータを読みます。0になる要素は捨てます。
func answeredQuestionIDs(rawQuery string) (valueobject.QuestionIDSet, error) {
	raw, err := answeredQuestionIDsValue(rawQuery)
	if err != nil {
		return nil, err
	}

	var ids []uint
	for element := range strings.SplitSeq(raw, ",") {
		if id := parseID(element); id != 0 {
			ids = append(ids, id)
		}
	}

	return valueobject.NewQuestionIDSet(ids), nil
}

// answeredQuestionIDsValue は、クエリから answered_question_ids の文字列を返します。
// 解釈はRails（Rack）に合わせ、出現順に意味があるため url.Values を使いません。
//   - 同じキーは後の値が残ります。「=」の無いキーは値なしです。
//   - 値（空文字を含む）の後に配列やハッシュの形が来る場合と、
//     配列やハッシュの形が最後に残る場合はエラーです。
//   - 「=」の無い「[]」は、値のある指定の後でなければ読み飛ばします。
func answeredQuestionIDsValue(rawQuery string) (string, error) {
	const bracket = answeredQuestionIDsKey + "["

	var value string
	var hasValue, isContainer bool
	for pair := range strings.SplitSeq(rawQuery, "&") {
		rawKey, rawValue, assigned := strings.Cut(pair, "=")
		key, keyErr := url.QueryUnescape(rawKey)
		decoded, valueErr := url.QueryUnescape(rawValue)
		if keyErr != nil || valueErr != nil {
			// 壊れた%エンコードの組は、他のエンドポイント（url.Values）と同じく無視します。
			continue
		}

		switch {
		case key == answeredQuestionIDsKey:
			value, hasValue, isContainer = decoded, assigned, false
		case key == bracket+"]" && !assigned && !hasValue:
			// 「=」の無い「[]」は値を持たないので読み飛ばします。
		case len(key) > len(bracket) && strings.HasPrefix(key, bracket):
			if hasValue {
				return "", errAnsweredQuestionIDsMissing{}
			}
			isContainer = true
		}
	}
	if isContainer {
		return "", errAnsweredQuestionIDsMissing{}
	}

	return value, nil
}
