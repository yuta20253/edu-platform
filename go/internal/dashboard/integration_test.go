package dashboard_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/dashboard"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering"
	"github.com/yuta20253/edu-platform/go/internal/shared/currentuser"
	"github.com/yuta20253/edu-platform/go/internal/shared/middleware"
	"github.com/yuta20253/edu-platform/go/internal/shared/redisclient"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

func TestDashboard(t *testing.T) {
	t.Run("目標と件数をまとめて取得", assertFetchesTogether)
	t.Run("期限の近い5件を順に返す", assertFiveNearest)
	t.Run("削除済みと他人の目標を含まない", assertExcludesOthers)
	t.Run("未認証と生徒以外は拒否", assertRejects)
	t.Run("解答の記録が件数に反映される", assertReflectsAnswer)
}

// server は、本番と同じ Context とルートを、テスト用の認証で組み立てた状態です。
type server struct {
	tx     *gorm.DB
	client *redis.Client
	router *gin.Engine
	userID uint
}

func newServer(t *testing.T) server {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.TaskUnits, testdb.QuestionHistories, testdb.QuestionHints)
	s := server{tx: testdb.Begin(t, db), client: openRedis(t)}
	s.userID = s.student(t)

	enforcer, err := casbin.NewEnforcer("../../model.conf", "../../configs/casbin_policy.csv")
	if err != nil {
		t.Fatalf("NewEnforcer() error = %v", err)
	}
	logger := slog.New(slog.DiscardHandler)
	curriculumContext := curriculum.NewContext(s.tx, nil)
	goals := goalmanagement.NewContext(s.tx, nil, curriculumContext)
	tasks := taskmanagement.NewContext(s.tx, goals, nil, nil)
	// 過去の時刻にすると、件数のキーが加算の直後に失効する
	now := time.Now()
	answers := questionanswering.NewContext(s.tx, logger, s.client,
		func() time.Time { return now }, tasks, curriculumContext, goals)

	// トークンは「ロール:利用者の識別子」
	auth := middleware.AuthMiddleware(
		func(_ context.Context, token string) (currentuser.User, bool, error) {
			role, id, found := strings.Cut(token, ":")
			n, err := strconv.ParseUint(id, 10, 64)

			return currentuser.User{AccountID: uint(n), Role: role}, found && err == nil, nil
		})
	s.router = gin.New()
	s.router.Use(middleware.ErrorHandler(logger))
	api := s.router.Group("/api/v1")
	dashboard.NewContext(logger, goals, answers).
		RegisterRoutes(api, auth, middleware.RequireRole(enforcer))
	answers.RegisterRoutes(api, auth, middleware.RequireRole(enforcer))

	return s
}

func openRedis(t *testing.T) *redis.Client {
	t.Helper()

	client, err := redisclient.Open(os.Getenv("TEST_REDIS_URL"))
	if err != nil {
		t.Fatalf("Open() error = %v（TEST_REDIS_URLを設定してください）", err)
	}
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})
	// Redisを書き換えるため、開発用の番号(0)には接続しない
	if client.Options().DB == 0 {
		t.Fatalf("TEST_REDIS_URLの接続先のDB番号が0です。テスト用の番号を指定してください")
	}

	return client
}

// student は、生徒を作り、当日の解答件数のキーをテストの終了時に削除します。
func (s server) student(t *testing.T) uint {
	t.Helper()

	suffix := testdb.Unique(t)
	id := testdb.Insert(t, s.tx, testdb.Users, map[string]any{
		"email": "dashboard" + suffix + "@example.com", "encrypted_password": "x",
		"jti": "jti-" + suffix,
	})
	t.Cleanup(func() {
		// t.Context() は後片付けの時点で取り消されている
		ctx := context.Background()
		pattern := fmt.Sprintf("student:today_answer_count:%d:*", id)
		keys, err := s.client.Keys(ctx, pattern).Result()
		if err == nil && len(keys) > 0 {
			err = s.client.Del(ctx, keys...).Err()
		}
		if err != nil {
			t.Logf("キーを削除できませんでした: %v", err)
		}
	})

	return id
}

func (s server) goal(t *testing.T, userID uint, dueDate string, extra map[string]any) uint {
	t.Helper()

	values := map[string]any{"user_id": userID, "title": "目標", "due_date": dueDate}
	for k, v := range extra {
		values[k] = v
	}

	return testdb.Insert(t, s.tx, testdb.Goals, values)
}

// send は、token があれば付けて送ります。
func (s server) send(method, path, body, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	s.router.ServeHTTP(w, req)

	return w
}

func (s server) token(role string) string { return fmt.Sprintf("%s:%d", role, s.userID) }

type dashboardBody struct {
	Goals []struct {
		ID    uint `json:"id"`
		Tasks []struct {
			ID    uint `json:"id"`
			Units []struct {
				ID uint `json:"id"`
			} `json:"units"`
		} `json:"tasks"`
	} `json:"goals"`
	TodayAnswerCount int `json:"today_answer_count"`
}

func (b dashboardBody) goalIDs() []uint {
	ids := make([]uint, 0, len(b.Goals))
	for _, g := range b.Goals {
		ids = append(ids, g.ID)
	}

	return ids
}

// show は、生徒としてダッシュボードを取得します。
func (s server) show(t *testing.T) dashboardBody {
	t.Helper()

	w := s.send(http.MethodGet, "/api/v1/student/dashboard", "", s.token("student"))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200（%s）", w.Code, w.Body.String())
	}
	var body dashboardBody
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("本文の解析に失敗しました: %v（%s）", err, w.Body.String())
	}

	return body
}

// task は、目標に紐づき、2問の単元を持つタスクです。
type task struct {
	id, unitID uint
	questions  [2]uint
	choices    [2]uint
}

func (s server) task(t *testing.T, goalID uint) task {
	t.Helper()

	insert := func(table testdb.Table, values map[string]any) uint {
		t.Helper()

		return testdb.Insert(t, s.tx, table, values)
	}
	var created task
	created.id = insert(testdb.Tasks, map[string]any{
		"user_id": s.userID, "goal_id": goalID, "title": "タスク", "content": "内容",
	})
	subject := insert(testdb.Subjects, map[string]any{"name": "教科" + testdb.Unique(t)})
	course := insert(testdb.Courses, map[string]any{"subject_id": subject, "level_name": "標準"})
	created.unitID = insert(testdb.Units,
		map[string]any{"course_id": course, "unit_name": "単元"})
	insert(testdb.TaskUnits, map[string]any{"task_id": created.id, "unit_id": created.unitID})
	for i := range created.questions {
		created.questions[i] = insert(testdb.Questions, map[string]any{
			"unit_id": created.unitID, "question_text": "問題", "correct_answer": "1",
		})
		created.choices[i] = insert(testdb.QuestionChoices,
			map[string]any{"question_id": created.questions[i], "choice_number": 1})
	}

	return created
}

// answer は、生徒として task の i 番目の問題の解答を登録します。
func (s server) answer(t *testing.T, task task, i int) {
	t.Helper()

	path := fmt.Sprintf("/api/v1/student/tasks/%d/units/%d/answers", task.id, task.unitID)
	body := fmt.Sprintf(`{"question_id":%d,"question_choice_id":%d}`,
		task.questions[i], task.choices[i])
	w := s.send(http.MethodPost, path, body, s.token("student"))
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201（%s）", w.Code, w.Body.String())
	}
}

func assertFetchesTogether(t *testing.T) {
	s := newServer(t)
	goalID := s.goal(t, s.userID, "2027-02-01", nil)
	created := s.task(t, goalID)
	s.answer(t, created, 0)

	got := s.show(t)

	if !slices.Equal(got.goalIDs(), []uint{goalID}) || got.TodayAnswerCount != 1 {
		t.Fatalf("dashboard = %+v", got)
	}
	tasks := got.Goals[0].Tasks
	if len(tasks) != 1 || tasks[0].ID != created.id ||
		len(tasks[0].Units) != 1 || tasks[0].Units[0].ID != created.unitID {
		t.Errorf("tasks = %+v", tasks)
	}
}

func assertFiveNearest(t *testing.T) {
	s := newServer(t)
	sixth := s.goal(t, s.userID, "2027-06-01", nil)
	fourth := s.goal(t, s.userID, "2027-04-01", nil)
	first := s.goal(t, s.userID, "2027-01-01", nil)
	second := s.goal(t, s.userID, "2027-03-01", nil)
	third := s.goal(t, s.userID, "2027-03-01", nil)
	fifth := s.goal(t, s.userID, "2027-05-01", nil)

	got := s.show(t).goalIDs()

	want := []uint{first, second, third, fourth, fifth}
	if !slices.Equal(got, want) {
		t.Errorf("ids = %v, want %v（%d は含めない）", got, want, sixth)
	}
}

func assertExcludesOthers(t *testing.T) {
	s := newServer(t)
	own := s.goal(t, s.userID, "2027-02-01", nil)
	s.goal(t, s.student(t), "2027-01-01", nil)
	s.goal(t, s.userID, "2027-01-01", map[string]any{"deleted_at": time.Now().UTC()})

	if got := s.show(t).goalIDs(); !slices.Equal(got, []uint{own}) {
		t.Errorf("ids = %v, want [%d]", got, own)
	}
}

func assertRejects(t *testing.T) {
	s := newServer(t)
	forbidden := `{"errors":["この操作を行う権限がありません"]}`

	for _, tt := range []struct {
		name, token, body string
		status            int
	}{
		{name: "未認証", status: http.StatusUnauthorized},
		{name: "teacher", token: s.token("teacher"), body: forbidden, status: http.StatusForbidden},
		{name: "admin", token: s.token("admin"), body: forbidden, status: http.StatusForbidden},
	} {
		w := s.send(http.MethodGet, "/api/v1/student/dashboard", "", tt.token)

		if w.Code != tt.status || (tt.body != "" && w.Body.String() != tt.body) {
			t.Errorf("%s: status = %d, body = %s", tt.name, w.Code, w.Body.String())
		}
	}
}

func assertReflectsAnswer(t *testing.T) {
	s := newServer(t)
	created := s.task(t, s.goal(t, s.userID, "2027-02-01", nil))

	for i := range created.questions {
		if got := s.show(t).TodayAnswerCount; got != i {
			t.Errorf("解答前の件数 = %d, want %d", got, i)
		}
		s.answer(t, created, i)
	}
	if got := s.show(t).TodayAnswerCount; got != 2 {
		t.Errorf("解答後の件数 = %d, want 2", got)
	}
}
