package handler_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// submitTasks は、studentID の ownTaskID だけを持ちます。
type submitTasks struct {
	application.TaskUnitDirectory
	goalID *uint
}

func (f submitTasks) FindTask(
	_ context.Context, taskID, userID uint,
) (application.TaskRef, error) {
	if taskID != ownTaskID || userID != studentID {
		return application.TaskRef{}, domain.ErrTaskNotFound
	}

	return application.TaskRef{GoalID: f.goalID}, nil
}

func (submitTasks) FindTaskUnitIDs(context.Context, uint) (valueobject.UnitIDSet, error) {
	return valueobject.NewUnitIDSet([]uint{linkedUnitID}), nil
}

// submitDirectories は、対象の問題が2件で、書き込みは成功します。
type submitDirectories struct{}

func (submitDirectories) CountQuestions(context.Context, valueobject.UnitIDSet) (int, error) {
	return 2, nil
}

func (submitDirectories) UpdateTaskStatus(
	context.Context, uint, valueobject.TaskProgress,
) error {
	return nil
}

func (submitDirectories) ReevaluateGoalStatus(context.Context, uint) error { return nil }

type submitHistories struct {
	repository.QuestionHistoryRepository
}

func (submitHistories) CountAnsweredByTask(context.Context, uint, uint) (int, error) {
	return 1, nil
}

// submit は、本番と同じパスのルーターへ PATCH します。
func submit(
	t *testing.T, userID uint, goalID *uint, path, body string,
) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	directories := submitDirectories{}
	h := handler.NewSubmissionHandler(usecase.NewSubmitTaskUseCase(
		submitTasks{goalID: goalID}, directories, submitHistories{},
		service.NewTaskCompletionPolicy(), directories, directories, testdb.Open(t),
	))
	router := newStudentRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), userID)
	router.PATCH("/api/v1/student/tasks/:id/submission", h.UpdateSubmission)

	w := httptest.NewRecorder()
	router.ServeHTTP(w,
		httptest.NewRequest(http.MethodPatch, path, strings.NewReader(body)))

	return w
}

const (
	submissionPath = "/api/v1/student/tasks/5/submission"
	progressBody   = `{"status":"in_progress"}`
)

func TestSubmissionHandler_UpdateSubmission(t *testing.T) {
	t.Run("200とstatus", func(t *testing.T) {
		w := submit(t, studentID, new(uint(1)), submissionPath, "{}")
		requireResponse(t, w, http.StatusOK, progressBody)
	})

	t.Run("本文なしで成功する", func(t *testing.T) {
		for _, body := range []string{"", `{"broken":`} {
			w := submit(t, studentID, new(uint(1)), submissionPath, body)
			requireResponse(t, w, http.StatusOK, progressBody)
		}
	})

	t.Run("タスクの不存在は404", func(t *testing.T) {
		for _, path := range []string{
			"/api/v1/student/tasks/6/submission", "/api/v1/student/tasks/abc/submission",
		} {
			w := submit(t, studentID, new(uint(1)), path, "")
			requireResponse(t, w, http.StatusNotFound, taskNotFoundBody)
		}
	})

	t.Run("目標が無ければ404", func(t *testing.T) {
		w := submit(t, studentID, nil, submissionPath, "")
		requireResponse(t, w, http.StatusNotFound, `{"errors":["目標が見つかりません"]}`)
	})

	t.Run("current userが無いと401", func(t *testing.T) {
		w := submit(t, 0, new(uint(1)), submissionPath, "")
		requireResponse(t, w, http.StatusUnauthorized, `{"errors":["ログインしてください"]}`)
	})
}
