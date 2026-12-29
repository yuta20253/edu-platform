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

// bindJSON は、本文を req に読み込みます。空の本文と、オブジェクトでない本文は、
// キーが無いのと同じ扱いにするため、req を変えずに nil を返します。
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
// 検証の失敗はすべてまとめた422のエラーで、他Contextの参照の失敗はそのまま返します。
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
	messages = append(messages, validationMessages(draftTask, body.Priority == nil, dateErr)...)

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

// ownsGoal は、goalID の目標が利用者のものかを返します。goalID が未指定の場合は偽です。
func (h *DraftTaskHandler) ownsGoal(
	ctx context.Context, userID uint, goalID *uint,
) (bool, error) {
	if goalID == nil {
		return false, nil
	}

	return h.goals.IsOwnedByUser(ctx, *goalID, userID)
}

// validationMessages は、Validate の失敗のメッセージを返します。
// 優先度が未指定の場合は未入力のメッセージにし、期限日を解釈できない場合は未入力を加えません。
func validationMessages(
	draftTask *application.DraftTask, noPriority bool, dateErr error,
) []string {
	var messages []string
	for _, err := range unjoin(draftTask.Validate()) {
		if dateErr != nil && errors.Is(err, application.ErrDueDateRequired) {
			continue
		}
		if noPriority && errors.Is(err, application.ErrInvalidPriority) {
			err = application.ErrPriorityRequired
		}
		messages = append(messages, err.Error())
	}

	return messages
}

// unjoin は、errors.Join でまとめたエラーを、個々のエラーに分けます。
func unjoin(err error) []error {
	if err == nil {
		return nil
	}

	var joined interface{ Unwrap() []error }
	if errors.As(err, &joined) {
		return joined.Unwrap()
	}

	return []error{err}
}
