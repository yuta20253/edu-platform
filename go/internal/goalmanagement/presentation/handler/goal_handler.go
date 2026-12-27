// Package handler は、goal-management のHandlerを提供します。
package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/presentation/response"
	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/pagination"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

const (
	defaultPerPage = 5
	maxPerPage     = 100
)

// requestError は、利用者に返すメッセージを持つエラーです。
type requestError struct {
	status   int
	messages []string
}

func (e *requestError) Error() string { return strings.Join(e.messages, "、") }

func (e *requestError) StatusCode() int { return e.status }

func (e *requestError) LogLevel() slog.Level { return slog.LevelInfo }

// Messages は、レスポンスの errors 配列に入れるメッセージを返します。
func (e *requestError) Messages() []string { return e.messages }

func newRequestError(status int, messages ...string) *requestError {
	return &requestError{status: status, messages: messages}
}

func unprocessable(messages ...string) *requestError {
	return newRequestError(http.StatusUnprocessableEntity, messages...)
}

var (
	errUnauthenticated = newRequestError(http.StatusUnauthorized, "ログインしてください")
	errMissingGoal     = newRequestError(http.StatusBadRequest, "必須パラメータ「goal」がありません")
	errMalformedBody   = newRequestError(http.StatusBadRequest, "リクエストの形式が正しくありません")
)

// toAppError は、goal-management のエラーを、ステータスを持つエラーにします。
// それ以外のエラーはそのまま返し、500にします。
func toAppError(err error) error {
	switch {
	case errors.Is(err, application.ErrGoalNotFound):
		return apperror.NewNotFound(application.ErrGoalNotFound.Error())
	case errors.Is(err, application.ErrGoalHasActiveTasks):
		return unprocessable(application.ErrGoalHasActiveTasks.Error())
	}

	return err
}

// GoalHandler は、生徒の目標のHandlerです。
type GoalHandler struct {
	db            *gorm.DB
	goalStore     *application.GoalStore
	taskDirectory application.TaskDirectory
	unitDirectory application.UnitDirectory
}

// NewGoalHandler は GoalHandler を返します。
func NewGoalHandler(
	db *gorm.DB,
	goalStore *application.GoalStore,
	taskDirectory application.TaskDirectory,
	unitDirectory application.UnitDirectory,
) *GoalHandler {
	return &GoalHandler{
		db: db, goalStore: goalStore,
		taskDirectory: taskDirectory, unitDirectory: unitDirectory,
	}
}

// ListGoals は、ログイン中の生徒の目標の一覧を返します（GET /api/v1/student/goals）。
// page・per_page が不正な場合は、エラーにせず既定値で処理します。
func (h *GoalHandler) ListGoals(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	page := max(request.ParseCount(c.Query("page")), 1)
	perPage := request.ParseCount(c.Query("per_page"))
	if perPage == 0 {
		perPage = defaultPerPage
	}
	perPage = min(perPage, maxPerPage)

	ctx := c.Request.Context()
	goals, total, err := h.goalStore.FindByUserID(ctx, user.AccountID, page, perPage)
	if err != nil {
		_ = c.Error(err)

		return
	}

	units, err := h.findUnits(ctx, goals)
	if err != nil {
		_ = c.Error(err)

		return
	}

	meta := pagination.NewMeta(page, perPage, total)
	if total == 0 {
		// 共通の Meta は0件を1ページとするが、この一覧は0ページにする
		meta.TotalPages = 0
	}

	c.JSON(http.StatusOK, response.NewGoalListResponse(goals, units, meta))
}

// ShowGoal は、目標と紐づくタスクを返します（GET /api/v1/student/goals/:id）。
func (h *GoalHandler) ShowGoal(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	goal, err := h.goalStore.FindByIDAndUserID(ctx, request.ParseID(c.Param("id")), user.AccountID)
	if err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	units, err := h.findUnits(ctx, []application.GoalWithTasks{*goal})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, response.NewGoalResponse(*goal, units))
}

// CreateGoal は、目標を作成して識別子を返します（POST /api/v1/student/goals）。
func (h *GoalHandler) CreateGoal(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	var req request.CreateGoalRequest
	if err := bindJSON(c, &req); err != nil {
		_ = c.Error(err)

		return
	}
	body, ok := req.Body()
	if !ok {
		_ = c.Error(errMissingGoal)

		return
	}

	goal := &application.Goal{UserID: user.AccountID, Status: application.GoalStatusNotStarted}
	if err := apply(goal, body.Title, body.Description, body.DueDate); err != nil {
		_ = c.Error(err)

		return
	}

	if err := h.goalStore.Create(c.Request.Context(), goal); err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusCreated, goal.ID)
}

// UpdateGoal は、目標を更新して識別子を返します（PATCH /api/v1/student/goals/:id）。
// 存在しない目標は、本文が不正でも404にします。
func (h *GoalHandler) UpdateGoal(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	found, err := h.goalStore.FindByIDAndUserID(ctx, request.ParseID(c.Param("id")), user.AccountID)
	if err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	var req request.UpdateGoalRequest
	if err = bindJSON(c, &req); err != nil {
		_ = c.Error(err)

		return
	}
	body, ok := req.Body()
	if !ok {
		_ = c.Error(errMissingGoal)

		return
	}

	goal := found.Goal
	if err = apply(goal, body.Title, body.Description, body.DueDate); err != nil {
		_ = c.Error(err)

		return
	}

	if err = h.goalStore.Update(ctx, goal); err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusOK, goal.ID)
}

// DeleteGoal は、目標を論理削除します（DELETE /api/v1/student/goals/:id）。
// 判定から削除までの間にタスクの状態が変わらないように、目標とタスクの行をロックします。
func (h *GoalHandler) DeleteGoal(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	id := request.ParseID(c.Param("id"))
	err := gormtx.RunInTx(c.Request.Context(), h.db,
		func(ctx context.Context, _ *gorm.DB) error {
			goal, err := h.goalStore.FindByIDAndUserIDForUpdate(ctx, id, user.AccountID)
			if err != nil {
				return err
			}

			statuses, err := h.taskDirectory.FindTaskStatusesByGoalID(ctx, goal.ID, true)
			if err != nil {
				return err
			}
			if err = goal.CanDelete(statuses); err != nil {
				return err
			}

			return h.goalStore.SoftDelete(ctx, goal.ID)
		})
	if err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	c.Status(http.StatusNoContent)
}

// findUnits は、goals のすべてのタスクの単元の情報を、1回の呼び出しで取得します。
func (h *GoalHandler) findUnits(
	ctx context.Context, goals []application.GoalWithTasks,
) ([]application.UnitRef, error) {
	seen := map[uint]bool{}
	ids := []uint{}
	for _, g := range goals {
		for _, t := range g.Tasks {
			for _, id := range t.UnitIDs {
				if !seen[id] {
					seen[id] = true
					ids = append(ids, id)
				}
			}
		}
	}

	return h.unitDirectory.FindUnitsByIDs(ctx, ids)
}

// currentUser は、current user を取り出します。無い場合は401にして、ok を偽にします。
func currentUser(c *gin.Context) (currentuser.User, bool) {
	user, ok := currentuser.FromContext(c.Request.Context())
	if !ok {
		_ = c.Error(errUnauthenticated)
	}

	return user, ok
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

// apply は、入力を goal に反映して検証します。失敗はすべてまとめた422のエラーです。
// 期限日を解釈できない場合は、そのメッセージを先頭にし、期限日の未入力は加えません。
func apply(goal *application.Goal, title, description, dueDate request.LooseString) error {
	goal.Title = valueOf(title)
	goal.Description = description.Ptr()

	parsed, dateErr := application.NewDueDate(valueOf(dueDate))
	goal.DueDate = parsed

	var messages []string
	if dateErr != nil {
		messages = append(messages, dateErr.Error())
	}
	for _, err := range unjoin(goal.Validate()) {
		if dateErr != nil && errors.Is(err, application.ErrDueDateRequired) {
			continue
		}
		messages = append(messages, err.Error())
	}

	if len(messages) > 0 {
		return unprocessable(messages...)
	}

	return nil
}

func valueOf(s request.LooseString) string {
	if p := s.Ptr(); p != nil {
		return *p
	}

	return ""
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
