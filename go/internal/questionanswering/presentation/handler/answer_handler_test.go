package handler_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/service"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

// answerQuestions は、問題11の選択肢101（番号3）だけを受け付けます。正解は1です。
type answerQuestions struct{ application.QuestionDirectory }

func (answerQuestions) FindQuestionForAnswerUpdate(
	_ context.Context, questionID, choiceID uint,
) (application.AnswerUpdateTargetRef, error) {
	if questionID != 11 || choiceID != 101 {
		return application.AnswerUpdateTargetRef{}, domain.ErrInvalidQuestionChoice
	}

	return application.AnswerUpdateTargetRef{SelectedChoiceNumber: 3, CorrectAnswer: "1"}, nil
}

func (answerQuestions) FindQuestionForAnswer(
	context.Context, uint, uint, uint,
) (application.AnswerTargetRef, error) {
	return application.AnswerTargetRef{
		CourseID: 2, SelectedChoiceNumber: 3, CorrectAnswer: "1",
	}, nil
}

type answerHistories struct {
	repository.QuestionHistoryRepository
	existing       *entity.QuestionHistory
	saved, updated []*entity.QuestionHistory
}

func (f *answerHistories) Create(_ context.Context, h *entity.QuestionHistory) error {
	f.saved = append(f.saved, h)

	return nil
}

func (f *answerHistories) FindByAnswerKey(
	context.Context, uint, uint, uint, uint,
) (*entity.QuestionHistory, error) {
	if f.existing == nil {
		return nil, domain.ErrQuestionHistoryNotFound
	}

	return f.existing, nil
}

func (f *answerHistories) Update(_ context.Context, h *entity.QuestionHistory) error {
	f.updated = append(f.updated, h)

	return nil
}

type noopCounter struct {
	repository.TodayAnswerCountRepository
}

func (noopCounter) Increment(context.Context, uint) error { return nil }

const (
	answersPath = "/api/v1/student/tasks/5/units/3/answers"
	updatePath  = answersPath + "/update"
	answerBody  = `{"question_id":11,"question_choice_id":101,"answer_text":"解答",` +
		`"time_spent_sec":30,"explanation_viewed":true}`
	answeredBody = `{"selected_answer":3,"correct_answer":1,"is_correct":false}`
	requiredBody = `{"errors":["問題を入力してください","選択肢を入力してください"]}`
)

type answerFixture struct {
	histories *answerHistories
}

func newAnswerFixture() answerFixture {
	history := entity.ReconstructQuestionHistory(9, studentID, ownTaskID, 2, linkedUnitID,
		11, 101, nil, valueobject.TimeSpentSec{}, false, false, valueobject.AnsweredAt{})

	return answerFixture{histories: &answerHistories{existing: history}}
}

// send は、本番と同じパスのルーターへ送ります。
func (f answerFixture) send(
	t *testing.T, method, path, body string,
) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db := testdb.Open(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	judge := service.NewAnswerJudgePolicy()
	h := handler.NewAnswerHandler(
		usecase.NewCreateAnswerUseCase(fakeTasks{}, answerQuestions{}, f.histories,
			noopCounter{}, judge, db, time.Now, logger),
		usecase.NewUpdateAnswerUseCase(answerQuestions{}, f.histories, judge, db, time.Now),
	)
	router := newStudentRouter(logger, studentID)
	const base = "/api/v1/student/tasks/:id/units/:unit_id/answers"
	router.POST(base, h.CreateAnswer)
	router.PATCH(base+"/update", h.UpdateAnswer)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))

	return w
}

// newStudentRouter は、userID が0でなければ current user を格納するルーターを返します。
func newStudentRouter(logger *slog.Logger, userID uint) *gin.Engine {
	router := gin.New()
	router.Use(middleware.ErrorHandler(logger))
	router.Use(func(c *gin.Context) {
		if userID != 0 {
			ctx := currentuser.WithUser(c.Request.Context(),
				currentuser.User{AccountID: userID, Role: "student"})
			c.Request = c.Request.WithContext(ctx)
		}
	})

	return router
}

func (f answerFixture) post(t *testing.T, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	return f.send(t, http.MethodPost, path, body)
}

// requireOptionalFields は、answerBody の任意の3項目が解答履歴に渡ったことを確かめます。
func requireOptionalFields(t *testing.T, histories []*entity.QuestionHistory) {
	t.Helper()

	if len(histories) != 1 {
		t.Fatalf("histories = %+v, want 1件", histories)
	}
	h := histories[0]
	if text := h.AnswerText(); text == nil || *text != "解答" {
		t.Errorf("answer_text = %v, want 解答", text)
	}
	if sec := h.TimeSpentSec().Value(); sec == nil || *sec != 30 {
		t.Errorf("time_spent_sec = %v, want 30", sec)
	}
	if !h.ExplanationViewed() {
		t.Error("explanation_viewed = false, want true")
	}
}

func TestAnswerHandler_CreateAnswer(t *testing.T) {
	t.Run("201と3項目", func(t *testing.T) {
		f := newAnswerFixture()
		w := f.post(t, answersPath, answerBody)

		requireResponse(t, w, http.StatusCreated, answeredBody)
		requireOptionalFields(t, f.histories.saved)
	})

	t.Run("パスの識別子を読む", testAnswerPathParams)

	t.Run("整数でないタスクは422", func(t *testing.T) {
		w := newAnswerFixture().post(t,
			"/api/v1/student/tasks/abc/units/3/answers", answerBody)
		requireResponse(t, w, http.StatusUnprocessableEntity,
			`{"errors":["タスクが不正です"]}`)
	})

	t.Run("タスクの不存在は422", func(t *testing.T) {
		w := newAnswerFixture().post(t, "/api/v1/student/tasks/6/units/3/answers", answerBody)
		requireResponse(t, w, http.StatusUnprocessableEntity,
			`{"errors":["タスクが不正です"]}`)
	})

	t.Run("explanation_viewedの省略", func(t *testing.T) {
		f := newAnswerFixture()
		w := f.post(t, answersPath, `{"question_id":11,"question_choice_id":101}`)

		requireResponse(t, w, http.StatusCreated, answeredBody)
		if len(f.histories.saved) != 1 || f.histories.saved[0].ExplanationViewed() {
			t.Errorf("saved = %+v", f.histories.saved)
		}
	})

	t.Run("未入力は422", testAnswerRequired)

	t.Run("空の本文", func(t *testing.T) {
		w := newAnswerFixture().post(t, answersPath, "")
		requireResponse(t, w, http.StatusUnprocessableEntity, requiredBody)
	})

	t.Run("読めない本文", testAnswerMalformedBody)

	t.Run("current userが無いと401", testAnswerUnauthenticated)
}

func testAnswerPathParams(t *testing.T) {
	f := newAnswerFixture()
	// 本文の task_id・unit_id は使わない
	w := f.post(t, "/api/v1/student/tasks/5abc/units/3abc/answers",
		`{"task_id":6,"unit_id":4,"question_id":11,"question_choice_id":101}`)

	requireResponse(t, w, http.StatusCreated, answeredBody)
	if len(f.histories.saved) != 1 || f.histories.saved[0].TaskID() != ownTaskID ||
		f.histories.saved[0].UnitID() != linkedUnitID ||
		f.histories.saved[0].UserID() != studentID {
		t.Errorf("saved = %+v", f.histories.saved)
	}
}

func testAnswerRequired(t *testing.T) {
	// task などのキーでネストした本文は、未入力として扱う
	for _, body := range []string{`{}`, `null`, `{"answer":` + answerBody + `}`} {
		w := newAnswerFixture().post(t, answersPath, body)
		requireResponse(t, w, http.StatusUnprocessableEntity, requiredBody)
	}
}

func testAnswerMalformedBody(t *testing.T) {
	bodies := []string{
		`{"question_id":`, `{"question_id":"11"}`, `[]`, `{"explanation_viewed":"yes"}`,
	}
	for _, body := range bodies {
		f := newAnswerFixture()
		for _, request := range []struct{ method, path string }{
			{http.MethodPost, answersPath}, {http.MethodPatch, updatePath},
		} {
			w := f.send(t, request.method, request.path, body)
			requireResponse(t, w, http.StatusUnprocessableEntity,
				`{"errors":["リクエストの形式が正しくありません"]}`)
		}
		if len(f.histories.saved) != 0 || len(f.histories.updated) != 0 {
			t.Errorf("%s: 保存 = %v, 更新 = %v", body, f.histories.saved, f.histories.updated)
		}
	}
}

func testAnswerUnauthenticated(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := handler.NewAnswerHandler(nil, nil)
	for _, serve := range []gin.HandlerFunc{h.CreateAnswer, h.UpdateAnswer} {
		router := newStudentRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), 0)
		router.POST("/answers", serve)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/answers", nil))

		requireResponse(t, w, http.StatusUnauthorized, `{"errors":["ログインしてください"]}`)
	}
}

func TestAnswerHandler_UpdateAnswer(t *testing.T) {
	t.Run("200と3項目", func(t *testing.T) {
		f := newAnswerFixture()
		w := f.send(t, http.MethodPatch, updatePath, answerBody)

		requireResponse(t, w, http.StatusOK, answeredBody)
		var chosen []uint
		for _, h := range f.histories.updated {
			chosen = append(chosen, h.ID())
		}
		if !slices.Equal(chosen, []uint{9}) || len(f.histories.saved) != 0 {
			t.Errorf("更新 = %v, 保存 = %v", chosen, f.histories.saved)
		}
		requireOptionalFields(t, f.histories.updated)
	})

	t.Run("履歴が無ければ422", func(t *testing.T) {
		f := newAnswerFixture()
		f.histories.existing = nil

		requireResponse(t, f.send(t, http.MethodPatch, updatePath, answerBody),
			http.StatusUnprocessableEntity, `{"errors":["解答履歴が見つかりません"]}`)
	})
}
