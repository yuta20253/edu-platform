package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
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
	create *usecase.CreateAnswerUseCase, update *usecase.UpdateAnswerUseCase,
) *AnswerHandler {
	return &AnswerHandler{createUsecase: create, updateUsecase: update}
}

// CreateAnswer は、ログイン中の生徒の解答を登録します
// （POST /api/v1/student/tasks/:task_id/units/:unit_id/answers）。
// ルートのパラメータ名は、id がタスク、unit_id が単元です。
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

// UpdateAnswer は、ログイン中の生徒の解答を差し替えます
// （PATCH /api/v1/student/tasks/:task_id/units/:unit_id/answers/update）。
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

// bindAnswer は、リクエストボディを読みます。空の本文は、すべての項目が無いものとして扱います。
// JSONとして読めない本文と、型の違う値は422です。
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

// errMalformedBody は、リクエストボディが読めない場合の422のエラーです。
type errMalformedBody struct{ cause error }

func (errMalformedBody) Error() string { return "リクエストの形式が正しくありません" }

// StatusCode は422を返します。
func (errMalformedBody) StatusCode() int { return http.StatusUnprocessableEntity }

// LogLevel は slog.LevelInfo を返します。
func (errMalformedBody) LogLevel() slog.Level { return slog.LevelInfo }

// Unwrap は、読み込みに失敗した原因を返します。
func (e errMalformedBody) Unwrap() error { return e.cause }
