package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/presentation/request"
)

// readBody は、本文から作成の入力を読みます。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// 戻り値:
//   - request.CreateDraftTaskBody: 作成の入力
//   - error: 失敗の内容
//
// エラー:
//   - 400: draft_task が無いか、本文の形式が正しくない
func readBody(c *gin.Context) (request.CreateDraftTaskBody, error) {
	var req request.CreateDraftTaskRequest
	if err := bindJSON(c, &req); err != nil {
		return request.CreateDraftTaskBody{}, err
	}

	body, ok := req.Body()
	if !ok {
		return request.CreateDraftTaskBody{}, errMissingDraftTask
	}

	return body, nil
}

// bindJSON は、本文を req に読み込みます。
//
// 概要:
// 空の本文と、オブジェクトでない本文は、キーが無いのと同じ扱いにするため、
// req を変えずに nil を返します。
//
// 引数:
//   - c: リクエストのコンテキスト
//   - req: 読み込み先
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 400: 本文の形式が正しくない
func bindJSON(c *gin.Context, req any) error {
	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}

	if err = json.Unmarshal(raw, req); err != nil {
		var typeErr *json.UnmarshalTypeError
		if errors.As(err, &typeErr) && typeErr.Field == "" {
			return nil
		}

		return errMalformedBody
	}

	return nil
}

// buildDraftTask は、入力から下書きタスクを組み立てて検証します。
//
// 概要:
// 検証の失敗はすべてまとめて返し、他Contextの参照の失敗はそのまま返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 操作者の識別子
//   - body: 作成の入力
//
// 戻り値:
//   - *application.DraftTask: 組み立てた下書きタスク
//   - error: 失敗の内容
//
// エラー:
//   - 422: 入力の検証に失敗した
func (h *DraftTaskHandler) buildDraftTask(
	ctx context.Context, userID uint, body request.CreateDraftTaskBody,
) (*application.DraftTask, error) {
	dueDate, dateErr := application.NewDueDate(body.DueDate)
	estimatedTime := 0
	draftTask := &application.DraftTask{
		UserID: userID, GoalID: body.GoalID, Title: body.Title, Content: body.Content,
		DueDate: dueDate, Memo: body.Memo, Status: application.DraftTaskStatusNotStarted,
		EstimatedTime: &estimatedTime,
	}
	if body.Priority != nil {
		draftTask.Priority = application.DraftTaskPriority(*body.Priority)
	}

	var messages []string
	if body.GoalID == nil {
		messages = append(messages, application.ErrGoalRequired.Error())
	}
	invalid, err := validationMessages(draftTask, body.Priority == nil, dateErr)
	if err != nil {
		return nil, err
	}
	messages = append(messages, invalid...)

	owned, err := h.ownsGoal(ctx, userID, body.GoalID)
	if err != nil {
		return nil, err
	}
	if !owned {
		messages = append(messages, application.ErrGoalNotOwned.Error())
	}
	if dateErr != nil {
		messages = append(messages, dateErr.Error())
	}

	if len(body.UnitIDs) > 0 {
		exists, err := h.units.ExistsAll(ctx, body.UnitIDs)
		if err != nil {
			return nil, err
		}
		if !exists {
			messages = append(messages, application.ErrUnitNotFound.Error())
		}
	}

	if len(messages) > 0 {
		return nil, unprocessable(messages...)
	}

	return draftTask, nil
}

// ownsGoal は、goalID の目標が利用者のものかを返します。
//
// 概要:
// goalID が未指定の場合は偽です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - goalID: 目標の識別子
//
// 戻り値:
//   - bool: 利用者のものなら真
//   - error: 失敗の内容
func (h *DraftTaskHandler) ownsGoal(
	ctx context.Context, userID uint, goalID *uint,
) (bool, error) {
	if goalID == nil {
		return false, nil
	}

	return h.goals.IsOwnedByUser(ctx, *goalID, userID)
}

// validationMessages は、Validate の失敗のメッセージを返します。
//
// 概要:
// 優先度が未指定の場合は未入力のメッセージにし、期限日を解釈できない場合は未入力を加えません。
// 状態は入力で受け取らないため、状態の失敗はメッセージにせず、内部エラーとして返します。
//
// 引数:
//   - draftTask: 検証する下書きタスク
//   - noPriority: 優先度が未指定なら真
//   - dateErr: 期限日の解釈の失敗。無ければ nil
//
// 戻り値:
//   - []string: メッセージの一覧
//   - error: 失敗の内容
//
// エラー:
//   - ErrInvalidDraftTaskStatus: 状態が許容値の範囲外
func validationMessages(
	draftTask *application.DraftTask, noPriority bool, dateErr error,
) ([]string, error) {
	var messages []string
	for _, err := range unjoin(draftTask.Validate()) {
		if dateErr != nil && errors.Is(err, application.ErrDueDateRequired) {
			continue
		}
		if errors.Is(err, application.ErrInvalidDraftTaskStatus) {
			return nil, err
		}
		if noPriority && errors.Is(err, application.ErrInvalidPriority) {
			err = application.ErrPriorityRequired
		}
		messages = append(messages, err.Error())
	}

	return messages, nil
}
