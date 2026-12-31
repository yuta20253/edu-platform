package questionanswering_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// タスクと目標の状態の、DBの値です。
const (
	statusNotStarted = 0
	statusInProgress = 1
	statusCompleted  = 2
)

// goalTasks は、目標の再評価にタスクの状態を渡します。err を設定すると失敗します。
type goalTasks struct {
	tasks *taskmanagement.Context
	err   error
}

func (g *goalTasks) FindTaskStatusesByGoalID(
	ctx context.Context, goalID uint, forUpdate bool,
) (goalmanagement.TaskStatusSet, error) {
	if g.err != nil {
		return nil, g.err
	}
	statuses, err := g.tasks.FindTaskStatusesByGoalID(ctx, goalID, forUpdate)

	return goalmanagement.TaskStatusSet(statuses), err
}

// flow は、目標に紐づくタスクに2問の単元があり、解答がまだ無い状態です。
// 問題の正解はどちらも番号1の選択肢です。
type flow struct {
	env
	goalID, wrongChoiceID        uint
	secondQuestion, secondChoice uint
	goalTasks                    *goalTasks
	qa                           *questionanswering.Context
	router                       *gin.Engine
}

func newFlow(t *testing.T) flow {
	t.Helper()

	testdb.CreateTables(t, testdb.Open(t), testdb.TaskUnits, testdb.QuestionHints)
	f := flow{env: newEnv(t)}
	f.exec(t, "DELETE FROM question_histories WHERE user_id = ?", f.userID)
	f.goalID = testdb.Insert(t, f.tx, testdb.Goals,
		map[string]any{"user_id": f.userID, "title": "目標"})
	f.exec(t, "UPDATE tasks SET goal_id = ? WHERE id = ?", f.goalID, f.taskID)
	testdb.Insert(t, f.tx, testdb.TaskUnits,
		map[string]any{"task_id": f.taskID, "unit_id": f.unitID})
	f.wrongChoiceID = testdb.Insert(t, f.tx, testdb.QuestionChoices,
		map[string]any{"question_id": f.questionID, "choice_number": 2})
	f.secondQuestion = testdb.Insert(t, f.tx, testdb.Questions, map[string]any{
		"unit_id": f.unitID, "question_text": "問題2", "correct_answer": "1",
	})
	f.secondChoice = testdb.Insert(t, f.tx, testdb.QuestionChoices,
		map[string]any{"question_id": f.secondQuestion, "choice_number": 1})
	f.assemble(t)

	return f
}

// assemble は、認証をテスト用にして、本番と同じ Context とルートを組み立てます。
func (f *flow) assemble(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	enforcer, err := casbin.NewEnforcer("../../model.conf", "../../configs/casbin_policy.csv")
	if err != nil {
		t.Fatalf("NewEnforcer() error = %v", err)
	}
	f.goalTasks = &goalTasks{}
	curriculumContext := curriculum.NewContext(f.tx, nil)
	goals := goalmanagement.NewContext(f.tx, f.goalTasks, curriculumContext)
	f.goalTasks.tasks = taskmanagement.NewContext(f.tx, goals, nil, nil)
	logger := slog.New(slog.DiscardHandler)
	f.qa = questionanswering.NewContext(f.tx, logger, f.client,
		func() time.Time { return now }, f.goalTasks.tasks, curriculumContext, goals)

	// トークンは「ロール:利用者の識別子」
	auth := middleware.AuthMiddleware(
		func(_ context.Context, token string) (currentuser.User, bool, error) {
			role, id, found := strings.Cut(token, ":")
			n, err := strconv.ParseUint(id, 10, 64)

			return currentuser.User{AccountID: uint(n), Role: role}, found && err == nil, nil
		})
	f.router = gin.New()
	f.router.Use(middleware.ErrorHandler(logger))
	f.qa.RegisterRoutes(f.router.Group("/api/v1"), auth, middleware.RequireRole(enforcer))
}

func (f flow) exec(t *testing.T, query string, args ...any) {
	t.Helper()

	if err := f.tx.Exec(query, args...).Error; err != nil {
		t.Fatalf("SQLの実行に失敗しました(%s): %v", query, err)
	}
}

func (f flow) scan(t *testing.T, query string, args ...any) int {
	t.Helper()

	var value int
	if err := f.tx.Raw(query, args...).Scan(&value).Error; err != nil {
		t.Fatalf("SQLの実行に失敗しました(%s): %v", query, err)
	}

	return value
}

func (f flow) historyCount(t *testing.T) int {
	t.Helper()

	return f.scan(t, "SELECT COUNT(*) FROM question_histories WHERE user_id = ?", f.userID)
}

// requireStatuses は、タスクと目標の状態を確かめます。
func (f flow) requireStatuses(t *testing.T, task, goal int) {
	t.Helper()

	gotTask := f.scan(t, "SELECT status FROM tasks WHERE id = ?", f.taskID)
	gotGoal := f.scan(t, "SELECT status FROM goals WHERE id = ?", f.goalID)
	if gotTask != task || gotGoal != goal {
		t.Errorf("タスク = %d, 目標 = %d, want %d, %d", gotTask, gotGoal, task, goal)
	}
}

func (f flow) todayCount(t *testing.T) int {
	t.Helper()

	count, err := f.qa.FindTodayAnswerCount(t.Context(), f.userID)
	if err != nil {
		t.Fatalf("FindTodayAnswerCount() error = %v", err)
	}

	return count
}

// send は、token があれば付けて、タスク以下の path へ送ります。
func (f flow) send(method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method,
		fmt.Sprintf("/api/v1/student/tasks/%d%s", f.taskID, path), strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, req)

	return w
}

func (f flow) student() string { return fmt.Sprintf("student:%d", f.userID) }

func (f flow) unitPath(suffix string) string {
	return fmt.Sprintf("/units/%d%s", f.unitID, suffix)
}

func answerJSON(questionID, choiceID uint) string {
	return fmt.Sprintf(`{"question_id":%d,"question_choice_id":%d}`, questionID, choiceID)
}

func (f flow) register(questionID, choiceID uint, token string) *httptest.ResponseRecorder {
	return f.send(http.MethodPost, f.unitPath("/answers"),
		answerJSON(questionID, choiceID), token)
}

func (f flow) update(questionID, choiceID uint, token string) *httptest.ResponseRecorder {
	return f.send(http.MethodPatch, f.unitPath("/answers/update"),
		answerJSON(questionID, choiceID), token)
}

// answer は、生徒として解答を登録し、成功を確かめます。
func (f flow) answer(t *testing.T, questionID, choiceID uint) {
	t.Helper()

	requireCode(t, f.register(questionID, choiceID, f.student()), http.StatusCreated)
}

// requireSubmitted は、提出して、返る状態を確かめます。
func (f flow) requireSubmitted(t *testing.T, status string) {
	t.Helper()

	w := f.send(http.MethodPatch, "/submission", "", f.student())
	requireBody(t, w, http.StatusOK, `{"status":"`+status+`"}`)
}

func requireCode(t *testing.T, w *httptest.ResponseRecorder, code int) {
	t.Helper()

	if w.Code != code {
		t.Fatalf("status = %d, want %d（%s）", w.Code, code, w.Body.String())
	}
}

func requireBody(t *testing.T, w *httptest.ResponseRecorder, code int, body string) {
	t.Helper()

	if w.Code != code || w.Body.String() != body {
		t.Errorf("status = %d, body = %s, want %d, %s", w.Code, w.Body.String(), code, body)
	}
}

// list は、生徒として単元の下の一覧を取得し、最上位の配列を返します。
func (f flow) list(t *testing.T, suffix string) []map[string]any {
	t.Helper()

	w := f.send(http.MethodGet, f.unitPath(suffix), "", f.student())
	requireCode(t, w, http.StatusOK)
	var items []map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &items); err != nil {
		t.Fatalf("本文の解析に失敗しました: %v（%s）", err, w.Body.String())
	}

	return items
}

func TestAnswerAndSubmission(t *testing.T) {
	t.Run("登録後はansweredが真", assertAnswered)
	t.Run("登録で当日の解答件数が増え更新では増えない", assertTodayCount)
	t.Run("2回目の登録は500で1件のまま", assertDuplicate)
	t.Run("更新で確認表示の正誤が変わる", assertUpdateChangesResult)
	t.Run("全問解答の提出で完了し目標も再評価", assertSubmitCompleted)
	t.Run("一部解答の提出は進行中", assertSubmitInProgress)
	t.Run("未解答の提出は未着手", assertSubmitNotStarted)
	t.Run("削除済みの問題は数えない", assertSubmitSkipsDeleted)
	t.Run("目標の再評価の失敗でタスクも巻き戻る", assertSubmitRollback)
	t.Run("未認証と他ロールは拒否", assertRejectsRoles)
	t.Run("他の生徒のタスク", assertOthersTask)
	t.Run("他の生徒の履歴は更新できない", assertOthersHistory)
}

func assertAnswered(t *testing.T) {
	f := newFlow(t)
	f.answer(t, f.questionID, f.choiceID)

	for _, item := range f.list(t, "/questions") {
		want := item["id"] == float64(f.questionID)
		if item["answered"] != want {
			t.Errorf("item = %v, want answered = %v", item, want)
		}
	}
}

func assertTodayCount(t *testing.T) {
	f := newFlow(t)
	before := f.todayCount(t)

	f.answer(t, f.questionID, f.choiceID)
	if got := f.todayCount(t); got != before+1 {
		t.Errorf("登録後の件数 = %d, want %d", got, before+1)
	}

	requireCode(t, f.update(f.questionID, f.wrongChoiceID, f.student()), http.StatusOK)
	if got := f.todayCount(t); got != before+1 {
		t.Errorf("更新後の件数 = %d, want %d", got, before+1)
	}
}

func assertDuplicate(t *testing.T) {
	f := newFlow(t)
	f.answer(t, f.questionID, f.choiceID)
	count := f.todayCount(t)

	requireCode(t, f.register(f.questionID, f.wrongChoiceID, f.student()),
		http.StatusInternalServerError)
	if got := f.historyCount(t); got != 1 || f.todayCount(t) != count {
		t.Errorf("履歴 = %d件, 当日の件数 = %d", got, f.todayCount(t))
	}
}

func assertUpdateChangesResult(t *testing.T) {
	f := newFlow(t)
	f.answer(t, f.questionID, f.wrongChoiceID)
	suffix := fmt.Sprintf("/confirmation?answered_question_ids=%d", f.questionID)
	if got := f.list(t, suffix)[0]["is_correct"]; got != false {
		t.Errorf("更新前の is_correct = %v", got)
	}

	requireBody(t, f.update(f.questionID, f.choiceID, f.student()), http.StatusOK,
		`{"selected_answer":1,"correct_answer":1,"is_correct":true}`)
	if got := f.list(t, suffix)[0]["is_correct"]; got != true {
		t.Errorf("更新後の is_correct = %v", got)
	}
}

func assertSubmitCompleted(t *testing.T) {
	f := newFlow(t)
	f.answer(t, f.questionID, f.choiceID)
	f.answer(t, f.secondQuestion, f.secondChoice)

	f.requireSubmitted(t, "completed")
	f.requireStatuses(t, statusCompleted, statusCompleted)
}

func assertSubmitInProgress(t *testing.T) {
	f := newFlow(t)
	f.answer(t, f.questionID, f.choiceID)

	f.requireSubmitted(t, "in_progress")
	f.requireStatuses(t, statusInProgress, statusInProgress)
}

func assertSubmitNotStarted(t *testing.T) {
	f := newFlow(t)

	f.requireSubmitted(t, "not_started")
	f.requireStatuses(t, statusNotStarted, statusNotStarted)
}

func assertSubmitSkipsDeleted(t *testing.T) {
	f := newFlow(t)
	f.answer(t, f.secondQuestion, f.secondChoice)
	f.exec(t, "UPDATE questions SET deleted_at = ? WHERE id = ?", now, f.secondQuestion)

	// 削除済みの問題への解答を数えると、残りの1問と件数が一致して完了になる
	f.requireSubmitted(t, "not_started")
}

func assertSubmitRollback(t *testing.T) {
	f := newFlow(t)
	f.answer(t, f.questionID, f.choiceID)
	f.goalTasks.err = errors.New("タスクの状態を取得できません")

	w := f.send(http.MethodPatch, "/submission", "", f.student())
	requireCode(t, w, http.StatusInternalServerError)
	f.requireStatuses(t, statusNotStarted, statusNotStarted)
}

func assertRejectsRoles(t *testing.T) {
	f := newFlow(t)
	endpoints := []struct{ method, path string }{
		{http.MethodGet, f.unitPath("/questions")},
		{http.MethodGet, f.unitPath("/confirmation")},
		{http.MethodPost, f.unitPath("/answers")},
		{http.MethodPatch, f.unitPath("/answers/update")},
		{http.MethodPatch, "/submission"},
	}
	body := answerJSON(f.questionID, f.choiceID)

	for _, e := range endpoints {
		for token, code := range map[string]int{
			"":                                  http.StatusUnauthorized,
			fmt.Sprintf("teacher:%d", f.userID): http.StatusForbidden,
			fmt.Sprintf("admin:%d", f.userID):   http.StatusForbidden,
		} {
			if w := f.send(e.method, e.path, body, token); w.Code != code {
				t.Errorf("%s %s（%q）: status = %d, want %d",
					e.method, e.path, token, w.Code, code)
			}
		}
	}
	if got := f.historyCount(t); got != 0 {
		t.Errorf("履歴 = %d件, want 0", got)
	}
}

// otherStudent は、別の生徒を作り、そのトークンを返します。
func (f flow) otherStudent(t *testing.T) string {
	t.Helper()

	suffix := testdb.Unique(t)
	id := testdb.Insert(t, f.tx, testdb.Users, map[string]any{
		"email": "other" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})

	return fmt.Sprintf("student:%d", id)
}

func assertOthersTask(t *testing.T) {
	f := newFlow(t)
	other := f.otherStudent(t)

	requireBody(t, f.register(f.questionID, f.choiceID, other),
		http.StatusUnprocessableEntity, `{"errors":["タスクが不正です"]}`)
	requireBody(t, f.send(http.MethodPatch, "/submission", "", other),
		http.StatusNotFound, `{"errors":["タスクが見つかりません"]}`)
	if got := f.historyCount(t); got != 0 {
		t.Errorf("履歴 = %d件, want 0", got)
	}
}

func assertOthersHistory(t *testing.T) {
	f := newFlow(t)
	f.answer(t, f.questionID, f.choiceID)

	requireBody(t, f.update(f.questionID, f.wrongChoiceID, f.otherStudent(t)),
		http.StatusUnprocessableEntity, `{"errors":["解答履歴が見つかりません"]}`)
	got := f.scan(t, "SELECT question_choice_id FROM question_histories WHERE user_id = ?",
		f.userID)
	if got != int(f.choiceID) {
		t.Errorf("question_choice_id = %d, want %d", got, f.choiceID)
	}
}
