package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application/usecase"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/entity"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/presentation/handler"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
)

const studentID, ownTaskID, linkedUnitID uint = 7, 5, 3

// fakeTasks は、studentID の ownTaskID に linkedUnitID だけが紐づきます。
type fakeTasks struct{ application.TaskUnitDirectory }

func (fakeTasks) VerifyTaskUnit(_ context.Context, taskID, unitID, userID uint) error {
	if taskID != ownTaskID || userID != studentID {
		return domain.ErrTaskNotFound
	}
	if unitID != linkedUnitID {
		return domain.ErrUnitNotFound
	}

	return nil
}

type fakeQuestions struct {
	application.QuestionDirectory
	questions []application.QuestionRef
	err       error
}

func (f *fakeQuestions) FindUnitQuestions(
	context.Context, uint,
) ([]application.QuestionRef, error) {
	return f.questions, f.err
}

func (f *fakeQuestions) FindChoiceNumbers(
	context.Context, []uint,
) (map[uint]*int, error) {
	return map[uint]*int{100: new(3)}, nil
}

// fakeHistories は、問題1の解答履歴だけを持ちます。
type fakeHistories struct {
	repository.QuestionHistoryRepository
	history   *entity.QuestionHistory
	requested []valueobject.QuestionIDSet
}

func (f *fakeHistories) FindAnsweredQuestionIDs(
	context.Context, uint, uint, uint,
) (valueobject.QuestionIDSet, error) {
	return valueobject.NewQuestionIDSet([]uint{1}), nil
}

func (f *fakeHistories) FindByQuestionIDs(
	_ context.Context, _, _, _ uint, ids valueobject.QuestionIDSet,
) ([]*entity.QuestionHistory, error) {
	f.requested = append(f.requested, ids)
	if _, ok := ids[1]; !ok {
		return nil, nil
	}

	return []*entity.QuestionHistory{f.history}, nil
}

func question(id uint) application.QuestionRef {
	return application.QuestionRef{
		ID: id, UnitID: linkedUnitID, CourseID: 2, QuestionText: "問題", CorrectAnswer: "1",
		Hints: []application.QuestionHintRef{
			{ID: id * 10, QuestionID: id, StepNumber: new(1), HintText: new("ヒント")},
		},
		Choices: []application.QuestionChoiceRef{
			{ID: id * 100, QuestionID: id, ChoiceNumber: new(3), ChoiceText: new("選択肢")},
		},
	}
}

type fixture struct {
	questions *fakeQuestions
	histories *fakeHistories
	// userID が 0 なら、current user を格納しません。
	userID uint
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	spent, err := valueobject.NewTimeSpentSec(new(30))
	if err != nil {
		t.Fatalf("NewTimeSpentSec() error = %v", err)
	}
	history := entity.ReconstructQuestionHistory(1, studentID, ownTaskID, 2, linkedUnitID,
		1, 100, nil, spent, true, false, valueobject.AnsweredAt{})

	return &fixture{
		questions: &fakeQuestions{
			questions: []application.QuestionRef{question(1), question(2)},
		},
		histories: &fakeHistories{history: history},
		userID:    studentID,
	}
}

// get は、本番と同じパスのルーターへ GET します。
func (f *fixture) get(path string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(middleware.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil))))
	router.Use(func(c *gin.Context) {
		if f.userID != 0 {
			ctx := currentuser.WithUser(c.Request.Context(),
				currentuser.User{AccountID: f.userID, Role: "student"})
			c.Request = c.Request.WithContext(ctx)
		}
	})
	const base = "/api/v1/student/tasks/:id/units/:unit_id"
	questions := handler.NewQuestionHandler(
		usecase.NewListQuestionsUseCase(fakeTasks{}, f.questions, f.histories))
	router.GET(base+"/questions", questions.ListQuestions)
	confirmations := handler.NewConfirmationHandler(
		usecase.NewShowConfirmationUseCase(fakeTasks{}, f.questions, f.histories))
	router.GET(base+"/confirmation", confirmations.ShowConfirmation)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

	return w
}

const (
	questionsPath    = "/api/v1/student/tasks/5/units/3/questions"
	taskNotFoundBody = `{"errors":["タスクが見つかりません"]}`
	unitNotFoundBody = `{"errors":["単元が見つかりません"]}`
)

func requireResponse(t *testing.T, w *httptest.ResponseRecorder, code int, body string) {
	t.Helper()

	if w.Code != code || w.Body.String() != body {
		t.Errorf("status = %d, body = %s, want %d, %s", w.Code, w.Body.String(), code, body)
	}
}

// array は、200 の最上位が配列の本文を返します。
func array(t *testing.T, w *httptest.ResponseRecorder) []map[string]any {
	t.Helper()

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}
	var body []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("本文が配列ではありません: %v（%s）", err, w.Body.String())
	}

	return body
}

func keys(m map[string]any) []string {
	names := make([]string, 0, len(m))
	for name := range m {
		names = append(names, name)
	}
	slices.Sort(names)

	return names
}

func TestQuestionHandler_ListQuestions(t *testing.T) {
	t.Run("正常系は200", func(t *testing.T) {
		if w := newFixture(t).get(questionsPath); w.Code != http.StatusOK {
			t.Errorf("status = %d, want 200（%s）", w.Code, w.Body.String())
		}
	})

	t.Run("200で配列を返す", testListArray)

	t.Run("各キーを持つ", testListKeys)

	t.Run("correct_answerを含まない", testListHidesAnswer)

	t.Run("0件は空配列", func(t *testing.T) {
		f := newFixture(t)
		f.questions.questions = nil

		requireResponse(t, f.get(questionsPath), http.StatusOK, "[]")
	})

	t.Run("ルートのidをタスクとして読む", testListRouteParams)

	t.Run("整数でないidは404", func(t *testing.T) {
		w := newFixture(t).get("/api/v1/student/tasks/abc/units/3/questions")
		requireResponse(t, w, http.StatusNotFound, taskNotFoundBody)
	})

	t.Run("タスクが無いと404", func(t *testing.T) {
		w := newFixture(t).get("/api/v1/student/tasks/6/units/3/questions")
		requireResponse(t, w, http.StatusNotFound, taskNotFoundBody)
	})

	t.Run("単元が無いと404", func(t *testing.T) {
		w := newFixture(t).get("/api/v1/student/tasks/5/units/4/questions")
		requireResponse(t, w, http.StatusNotFound, unitNotFoundBody)
	})

	t.Run("current userが無いと401", func(t *testing.T) {
		f := newFixture(t)
		f.userID = 0

		requireResponse(t, f.get(questionsPath), http.StatusUnauthorized,
			`{"errors":["ログインしてください"]}`)
	})

	t.Run("取得に失敗すると500", func(t *testing.T) {
		f := newFixture(t)
		f.questions.err = errors.New("接続に失敗しました")

		requireResponse(t, f.get(questionsPath), http.StatusInternalServerError,
			`{"errors":["internal server error"]}`)
	})
}

func testListKeys(t *testing.T) {
	item := array(t, newFixture(t).get(questionsPath))[0]

	want := []string{"answered", "course_id", "id", "question_choices", "question_hints",
		"question_text", "unit_id"}
	if got := keys(item); !slices.Equal(got, want) {
		t.Errorf("キー = %v, want %v", got, want)
	}
	if item["unit_id"] != float64(linkedUnitID) || item["course_id"] != float64(2) ||
		item["question_text"] != "問題" {
		t.Errorf("item = %v", item)
	}
	for name, want := range map[string]map[string]any{
		"question_hints": {
			"id": float64(10), "question_id": float64(1),
			"step_number": float64(1), "hint_text": "ヒント",
		},
		"question_choices": {
			"id": float64(100), "question_id": float64(1),
			"choice_number": float64(3), "choice_text": "選択肢",
		},
	} {
		children, ok := item[name].([]any)
		if !ok || len(children) != 1 {
			t.Fatalf("%s = %v", name, item[name])
		}
		child, ok := children[0].(map[string]any)
		if !ok || !maps.Equal(child, want) {
			t.Errorf("%s = %v, want %v", name, children[0], want)
		}
	}
}

func testListArray(t *testing.T) {
	body := array(t, newFixture(t).get(questionsPath))
	if len(body) != 2 || body[0]["id"] != float64(1) || body[0]["answered"] != true ||
		body[1]["id"] != float64(2) || body[1]["answered"] != false {
		t.Errorf("body = %v", body)
	}
}

func testListHidesAnswer(t *testing.T) {
	for _, item := range array(t, newFixture(t).get(questionsPath)) {
		if _, ok := item["correct_answer"]; ok {
			t.Errorf("item = %v", item)
		}
	}
}

func testListRouteParams(t *testing.T) {
	// タスクは5、単元は3。取り違えるとタスクが見つからない
	w := newFixture(t).get("/api/v1/student/tasks/5abc/units/3abc/questions")
	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}
}
