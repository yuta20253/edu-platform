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

// ShowConfirmation は、ログイン中の生徒のタスクの単元の解答の状況を返します。
//
// 概要:
// GET /api/v1/student/tasks/:task_id/units/:unit_id/confirmation
// ルートのパラメータ名は、id がタスク、unit_id が単元です。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 400: answered_question_ids の形が正しくない
//   - 401: current user が無い
//   - 404: タスクが無い、または単元が紐づいていない
func (h *ConfirmationHandler) ShowConfirmation(c *gin.Context) {
	ctx := c.Request.Context()
	user, ok := currentuser.FromContext(ctx)
	if !ok {
		_ = c.Error(errUnauthenticated{})

		return
	}

	raw, isContainer, err := answeredQuestionIDsValue(c.Request.URL.RawQuery)
	if err != nil {
		// 型の衝突はクエリの解析の失敗なので、対象の確認より先に返します。
		_ = c.Error(err)

		return
	}
	// 配列やハッシュの形は、対象が無い場合の404より後に返すため、UseCaseへ渡します。
	var inputErr error
	if isContainer {
		inputErr = errAnsweredQuestionIDsMissing{}
	}
	confirmationItems, err := h.usecase.Execute(ctx, dto.ShowConfirmationQuery{
		UserID:              user.AccountID,
		TaskID:              parseID(c.Param("id")),
		UnitID:              parseID(c.Param("unit_id")),
		AnsweredQuestionIDs: parseQuestionIDs(raw),
		InputError:          inputErr,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewConfirmationResponse(confirmationItems))
}

// parseQuestionIDs は、カンマ区切りの識別子を読みます。
//
// 概要:
// 0になる要素は捨てます。
//
// 引数:
//   - raw: 読み取る文字列
//
// 戻り値:
//   - valueobject.QuestionIDSet: 識別子の集合
func parseQuestionIDs(raw string) valueobject.QuestionIDSet {
	var ids []uint
	for element := range strings.SplitSeq(raw, ",") {
		if id := parseID(element); id != 0 {
			ids = append(ids, id)
		}
	}

	return valueobject.NewQuestionIDSet(ids)
}

// answeredQuestionIDsValue は、クエリから answered_question_ids の文字列と、配列やハッシュの形が残ったかを返します。
//
// 概要:
// 出現順で解釈が変わるため、順序を保てない url.Values は使いません。
//   - 同じキーは後の値が残ります。「=」の無いキーは値なしです。
//   - 値（空文字を含む）の後に配列やハッシュの形が来る場合は、型の衝突のエラーです。
//   - 「=」の無い「[]」は、値のある指定の後でなければ読み飛ばします。
//
// 引数:
//   - rawQuery: URLのクエリ文字列
//
// 戻り値:
//   - string: answered_question_ids の文字列
//   - bool: 配列やハッシュの形が残れば真
//   - error: 失敗の内容
//
// エラー:
//   - 400: 値の後に配列やハッシュの形がある（型の衝突）
func answeredQuestionIDsValue(rawQuery string) (string, bool, error) {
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
				return "", false, errAnsweredQuestionIDsMissing{}
			}
			isContainer = true
		}
	}

	return value, isContainer, nil
}
