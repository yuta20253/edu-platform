// Package handler は、study-log Context のHTTPのHandlerです。
package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/apperror"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
	"github.com/yuta20253/edu-platform/go/internal/studylog/application"
	"github.com/yuta20253/edu-platform/go/internal/studylog/presentation/request"
	"github.com/yuta20253/edu-platform/go/internal/studylog/presentation/response"
)

// StudyLogHandler は、生徒の学習ログのHandlerです。
type StudyLogHandler struct {
	db      *gorm.DB
	store   *application.StudyLogStore
	tasks   application.TaskUnitDirectory
	starter application.TaskStarter
}

// errUnauthenticated は、current user が無い場合の401のエラーです。
type errUnauthenticated struct{}

// errAlreadyCompleted は、完了済みの学習ログを完了にしようとした場合の422のエラーです。
type errAlreadyCompleted struct{}

// NewStudyLogHandler は StudyLogHandler を返します。
func NewStudyLogHandler(
	db *gorm.DB,
	store *application.StudyLogStore,
	tasks application.TaskUnitDirectory,
	starter application.TaskStarter,
) *StudyLogHandler {
	return &StudyLogHandler{db: db, store: store, tasks: tasks, starter: starter}
}

// CreateStudyLog は、学習の開始を記録します（POST /api/v1/student/tasks/:id/units/:unit_id/study_logs）。
//
// 概要:
// 学習ログの作成とタスクの着手を1つのトランザクションで行います。
// 学習中の学習ログがあっても、新しく作成します。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 404: タスクが無いか他のユーザーのもの、または単元が紐づいていない
func (h *StudyLogHandler) CreateStudyLog(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	taskID, unitID := request.ParseID(c.Param("id")), request.ParseID(c.Param("unit_id"))
	if err := h.tasks.VerifyTaskUnit(ctx, taskID, unitID, user.AccountID); err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	studyLog := &application.StudyLog{
		UserID:    user.AccountID,
		TaskID:    taskID,
		UnitID:    unitID,
		Status:    application.StudyLogStatusStudying,
		StartedAt: time.Now().UTC(),
	}
	err := gormtx.RunInTx(ctx, h.db, func(ctx context.Context, _ *gorm.DB) error {
		if err := h.store.Create(ctx, studyLog); err != nil {
			return err
		}

		return h.starter.StartTask(ctx, taskID)
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	c.JSON(http.StatusCreated, response.CreateStudyLogResponse{StudyLogID: studyLog.ID})
}

// CompleteStudyLog は、学習ログを完了にします
// （PATCH /api/v1/student/tasks/:id/units/:unit_id/study_logs/:study_log_id）。
//
// 概要:
// タスクと目標の状態は変えません。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// エラー:
//   - 401: current user が無い
//   - 404: タスク・単元・学習ログが無いか、他のユーザーのものである
//   - 422: 完了済みである
func (h *StudyLogHandler) CompleteStudyLog(c *gin.Context) {
	user, ok := currentUser(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	taskID, unitID := request.ParseID(c.Param("id")), request.ParseID(c.Param("unit_id"))
	if err := h.tasks.VerifyTaskUnit(ctx, taskID, unitID, user.AccountID); err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	id := request.ParseID(c.Param("study_log_id"))
	studyLog, err := h.store.FindScoped(ctx, user.AccountID, taskID, unitID, id)
	if err == nil {
		err = studyLog.Complete(time.Now().UTC())
	}
	if err == nil {
		err = h.store.UpdateCompletion(ctx, studyLog)
	}
	if err != nil {
		_ = c.Error(toAppError(err))

		return
	}

	c.JSON(http.StatusOK, response.NewStudyLogResponse(studyLog))
}

func (errUnauthenticated) Error() string { return "ログインしてください" }

// StatusCode は401を返します。
func (errUnauthenticated) StatusCode() int { return http.StatusUnauthorized }

// LogLevel は slog.LevelInfo を返します。
func (errUnauthenticated) LogLevel() slog.Level { return slog.LevelInfo }

func (errAlreadyCompleted) Error() string { return application.ErrAlreadyCompleted.Error() }

// StatusCode は422を返します。
func (errAlreadyCompleted) StatusCode() int { return http.StatusUnprocessableEntity }

// LogLevel は slog.LevelInfo を返します。
func (errAlreadyCompleted) LogLevel() slog.Level { return slog.LevelInfo }

// currentUser は、current user を返します。
//
// 概要:
// 取り出せない場合は、401のエラーを c に登録します。
//
// 引数:
//   - c: リクエストのコンテキスト
//
// 戻り値:
//   - currentuser.User: current user
//   - bool: 取り出せたら真
func currentUser(c *gin.Context) (currentuser.User, bool) {
	user, ok := currentuser.FromContext(c.Request.Context())
	if !ok {
		_ = c.Error(errUnauthenticated{})
	}

	return user, ok
}

// toAppError は、study-log のエラーを、ステータスを持つエラーにします。
//
// 概要:
// それ以外のエラーはそのまま返し、500にします。
//
// 引数:
//   - err: 変換するエラー
//
// 戻り値:
//   - error: 失敗の内容
//
// エラー:
//   - 404: タスク・単元・学習ログが無い
//   - 422: 完了済み
func toAppError(err error) error {
	for _, notFound := range []error{
		application.ErrTaskNotFound,
		application.ErrUnitNotFound,
		application.ErrStudyLogNotFound,
	} {
		if errors.Is(err, notFound) {
			return apperror.NewNotFound(notFound.Error())
		}
	}
	if errors.Is(err, application.ErrAlreadyCompleted) {
		return errAlreadyCompleted{}
	}

	return err
}
