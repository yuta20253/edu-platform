package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/dto"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
)

// AnswerHandler は、解答の登録・更新のHandlerです。
type AnswerHandler struct {
	createUsecase *usecase.CreateAnswerUseCase
	updateUsecase *usecase.UpdateAnswerUseCase
}

// NewAnswerHandler は AnswerHandler を返します。
func NewAnswerHandler(
	create *usecase.CreateAnswerUseCase,
	update *usecase.UpdateAnswerUseCase,
) *AnswerHandler {
	return &AnswerHandler{createUsecase: create, updateUsecase: update}
}

// CreateAnswer は、ログイン中の生徒の解答を登録します（POST /api/v1/student/tasks/:task_id/units/:unit_id/answers）。
//
// 概要:
// ルートのパラメータ名は、id がタスク、unit_id が単元です。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 422: 本文がJSONとして読めない・型が違う、入力の不備、または対象が正しくない
func (h *AnswerHandler) CreateAnswer(c *gin.Context) {
	ctx := c.Request.Context()
	user, ok := currentuser.FromContext(ctx)
	if !ok {
		_ = c.Error(errUnauthenticated{})

		return
	}
	req, err := bindAnswer(c)
	if err != nil {
		_ = c.Error(err)

		return
	}

	result, err := h.createUsecase.Execute(ctx, dto.CreateAnswerCommand{
		UserID:            user.AccountID,
		TaskID:            parseID(c.Param("id")),
		UnitID:            parseID(c.Param("unit_id")),
		QuestionID:        req.QuestionID,
		QuestionChoiceID:  req.QuestionChoiceID,
		AnswerText:        req.AnswerText,
		TimeSpentSec:      req.TimeSpentSec,
		ExplanationViewed: req.ExplanationViewed != nil && *req.ExplanationViewed,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusCreated, response.NewAnswerResponse(result))
}

// UpdateAnswer は、ログイン中の生徒の解答を差し替えます（PATCH /api/v1/student/tasks/:task_id/units/:unit_id/answers）。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 422: 本文がJSONとして読めない・型が違う、入力の不備、選択肢が対象外、または解答履歴が無い
func (h *AnswerHandler) UpdateAnswer(c *gin.Context) {
	ctx := c.Request.Context()
	user, ok := currentuser.FromContext(ctx)
	if !ok {
		_ = c.Error(errUnauthenticated{})

		return
	}
	req, err := bindAnswer(c)
	if err != nil {
		_ = c.Error(err)

		return
	}

	result, err := h.updateUsecase.Execute(ctx, dto.UpdateAnswerCommand{
		UserID:            user.AccountID,
		TaskID:            parseID(c.Param("id")),
		UnitID:            parseID(c.Param("unit_id")),
		QuestionID:        req.QuestionID,
		QuestionChoiceID:  req.QuestionChoiceID,
		AnswerText:        req.AnswerText,
		TimeSpentSec:      req.TimeSpentSec,
		ExplanationViewed: req.ExplanationViewed != nil && *req.ExplanationViewed,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewAnswerResponse(result))
}

// bindAnswer は、リクエストボディを読みます。
//
// 概要:
// 空の本文は、すべての項目が無いものとして扱います。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// 戻り値:
//   - request.AnswerRequest: 読み取った値
//   - error: 失敗の内容
//
// エラー:
//   - 422: 本文がJSONとして読めない、または値の型が違う
func bindAnswer(c *gin.Context) (request.AnswerRequest, error) {
	var req request.AnswerRequest

	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return req, fmt.Errorf("リクエストボディの読み込みに失敗しました: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return req, nil
	}
	if err = json.Unmarshal(raw, &req); err != nil {
		return req, errMalformedBody{cause: err}
	}

	return req, nil
}
