package questionanswering_test

import (
	"context"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering"
	"github.com/yuta20253/edu-platform/go/internal/shared/redisclient"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// env は、公開操作を実 DB と Redis で通すためのデータです。
type env struct {
	tx                               *gorm.DB
	client                           *redis.Client
	userID, taskID, courseID, unitID uint
	questionID, choiceID             uint
}

// now は、当日の解答件数の日付の基準です。期限切れで消えないよう将来にします。
var now = time.Date(2099, 4, 1, 3, 0, 0, 0, time.UTC)

// answeredAt は、解答履歴の解答日時です。
var answeredAt = time.Date(2051, 6, 10, 3, 0, 0, 0, time.UTC)

func newEnv(t *testing.T) env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.QuestionHistories)
	e := env{tx: testdb.Begin(t, db), client: openRedis(t)}
	suffix := testdb.Unique(t)
	insert := func(table testdb.Table, values map[string]any) uint {
		t.Helper()

		return testdb.Insert(t, e.tx, table, values)
	}
	e.userID = insert(testdb.Users, map[string]any{
		"email": "qa" + suffix + "@example.com", "encrypted_password": "x", "jti": "jti-" + suffix,
	})
	e.taskID = insert(testdb.Tasks,
		map[string]any{"user_id": e.userID, "title": "タスク", "content": "内容"})
	subject := insert(testdb.Subjects, map[string]any{"name": "教科" + suffix})
	e.courseID = insert(testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	e.unitID = insert(testdb.Units,
		map[string]any{"course_id": e.courseID, "unit_name": "単元"})
	e.questionID = insert(testdb.Questions, map[string]any{
		"unit_id": e.unitID, "question_text": "問題", "correct_answer": "1",
	})
	e.choiceID = insert(testdb.QuestionChoices,
		map[string]any{"question_id": e.questionID, "choice_number": 1})
	insert(testdb.QuestionHistories, map[string]any{
		"user_id": e.userID, "task_id": e.taskID, "course_id": e.courseID, "unit_id": e.unitID,
		"question_id": e.questionID, "question_choice_id": e.choiceID, "is_correct": true,
		"answered_at": answeredAt,
	})

	return e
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

func newContext(db *gorm.DB, client *redis.Client) *questionanswering.Context {
	return questionanswering.NewContext(
		db, slog.New(slog.DiscardHandler), client, func() time.Time { return now },
		taskmanagement.NewContext(db, nil, nil, nil), curriculum.NewContext(db, nil),
		goalmanagement.NewContext(db, nil, nil))
}

func (e env) context() *questionanswering.Context { return newContext(e.tx, e.client) }

// failingContext は、DB の接続を閉じた Context です。
func (e env) failingContext(t *testing.T) *questionanswering.Context {
	t.Helper()

	closed := testdb.Open(t)
	sqlDB, err := closed.DB()
	if err == nil {
		err = sqlDB.Close()
	}
	if err != nil {
		t.Fatalf("接続を閉じられませんでした: %v", err)
	}

	return newContext(closed, e.client)
}

func TestContext_Handlers(t *testing.T) {
	t.Run("ルートを登録できる", func(t *testing.T) {
		gin.SetMode(gin.TestMode)
		router := gin.New()
		pass := func(*gin.Context) {}

		newContext(nil, nil).RegisterRoutes(router.Group("/api/v1"), pass, pass)

		var got []string
		for _, r := range router.Routes() {
			got = append(got, r.Method+" "+r.Path)
		}
		slices.Sort(got)
		const unit = "/api/v1/student/tasks/:id/units/:unit_id"
		want := []string{
			"GET " + unit + "/confirmation",
			"GET " + unit + "/questions",
			"PATCH /api/v1/student/tasks/:id/submission",
			"PATCH " + unit + "/answers/update",
			"POST " + unit + "/answers",
		}
		if !slices.Equal(got, want) {
			t.Errorf("routes = %v, want %v", got, want)
		}
	})
}

func TestContext_FindTodayAnswerCount(t *testing.T) {
	e := newEnv(t)
	suffix := testdb.Unique(t)
	// 他のテストとキーが重ならない利用者の識別子にする
	n, err := strconv.ParseUint(suffix, 16, 32)
	if err != nil {
		t.Fatalf("ParseUint() error = %v", err)
	}
	userID := uint(n)
	key := "student:today_answer_count:" + strconv.FormatUint(n, 10) + ":2099-04-01"
	if err = e.client.Set(t.Context(), key, 4, time.Minute).Err(); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	got, err := e.context().FindTodayAnswerCount(t.Context(), userID)
	if err != nil || got != 4 {
		t.Errorf("FindTodayAnswerCount() = %d, %v, want 4", got, err)
	}

	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = e.context().FindTodayAnswerCount(canceled, userID); err == nil {
		t.Error("FindTodayAnswerCount() error = nil, want error")
	}
}

func TestContext_FindStartedUnitIDs(t *testing.T) {
	e := newEnv(t)

	got, err := e.context().FindStartedUnitIDs(t.Context(), e.userID, e.taskID)
	if err != nil {
		t.Fatalf("FindStartedUnitIDs() error = %v", err)
	}
	if want := []uint{e.unitID}; !slices.Equal(got, want) {
		t.Errorf("FindStartedUnitIDs() = %v, want %v", got, want)
	}

	_, err = e.failingContext(t).FindStartedUnitIDs(t.Context(), e.userID, e.taskID)
	if err == nil {
		t.Error("FindStartedUnitIDs() error = nil, want error")
	}
}

func TestContext_Stats(t *testing.T) {
	e := newEnv(t)
	qa, ctx := e.context(), t.Context()
	count := questionanswering.AnswerCountStats{Total: 1, Correct: 1}
	byUser := []questionanswering.UserAnswerStats{{UserID: e.userID, Total: 1, Correct: 1}}
	day := time.Date(2051, 6, 10, 0, 0, 0, 0, time.UTC)

	got, err := qa.CountAnswers(ctx, e.userID)
	if err != nil || got != count {
		t.Errorf("CountAnswers() = %+v, %v", got, err)
	}
	got, err = qa.CountAnswersForUsers(ctx, []uint{e.userID})
	if err != nil || got != count {
		t.Errorf("CountAnswersForUsers() = %+v, %v", got, err)
	}
	units, err := qa.AggregateAnswersByUnit(ctx, e.userID)
	if err != nil || len(units) != 1 || units[0].UnitID != e.unitID ||
		units[0].CourseID != e.courseID || units[0].Total != 1 {
		t.Errorf("AggregateAnswersByUnit() = %+v, %v", units, err)
	}
	courses, err := qa.AggregateAnswersByCourse(ctx, e.userID, day, day)
	want := []questionanswering.CourseAnswerStats{{CourseID: e.courseID, Total: 1, Correct: 1}}
	if err != nil || !slices.Equal(courses, want) {
		t.Errorf("AggregateAnswersByCourse() = %+v, %v", courses, err)
	}
	users, err := qa.AggregateAnswersByUserForCourse(ctx, e.courseID)
	if err != nil || !slices.Equal(users, byUser) {
		t.Errorf("AggregateAnswersByUserForCourse() = %+v, %v", users, err)
	}
	users, err = qa.AggregateAnswersByUserForUnit(ctx, e.unitID)
	if err != nil || !slices.Equal(users, byUser) {
		t.Errorf("AggregateAnswersByUserForUnit() = %+v, %v", users, err)
	}
}

func TestContext_AdminStats(t *testing.T) {
	e := newEnv(t)
	qa, ctx := e.context(), t.Context()
	users, units := []uint{e.userID}, []uint{e.unitID}
	day := time.Date(2051, 6, 10, 0, 0, 0, 0, time.UTC)

	byUnit, err := qa.AggregateAdminAnswersByUnit(ctx, users, units, day, day)
	wantUnit := []questionanswering.UnitAdminAnswerStats{{UnitID: e.unitID, Total: 1, Correct: 1}}
	if err != nil || !slices.Equal(byUnit, wantUnit) {
		t.Errorf("AggregateAdminAnswersByUnit() = %+v, %v", byUnit, err)
	}
	byQuestion, err := qa.AggregateAdminAnswersByQuestion(ctx, users, nil, day, day)
	wantQuestion := []questionanswering.QuestionAdminAnswerStats{
		{QuestionID: e.questionID, UnitID: e.unitID, Total: 1, Correct: 1},
	}
	if err != nil || !slices.Equal(byQuestion, wantQuestion) {
		t.Errorf("AggregateAdminAnswersByQuestion() = %+v, %v", byQuestion, err)
	}
	byUser, err := qa.AggregateAdminAnswersByUser(ctx, users, nil, day, day)
	wantUser := []questionanswering.UserAdminAnswerStats{{UserID: e.userID, Total: 1, Correct: 1}}
	if err != nil || !slices.Equal(byUser, wantUser) {
		t.Errorf("AggregateAdminAnswersByUser() = %+v, %v", byUser, err)
	}
	byDate, err := qa.AggregateAdminAnswersByDate(ctx, users, nil, day, day)
	wantDate := []questionanswering.DateAdminAnswerStats{
		{Date: day, ActiveUserCount: 1, Total: 1, Correct: 1},
	}
	if err != nil || !slices.Equal(byDate, wantDate) {
		t.Errorf("AggregateAdminAnswersByDate() = %+v, %v", byDate, err)
	}
	// 解答が無い単元で絞り込むと、単元の指定が渡っていれば空になる
	others := []uint{e.unitID + 1}
	noUnit, err := qa.AggregateAdminAnswersByUnit(ctx, users, others, day, day)
	if err != nil || len(noUnit) != 0 {
		t.Errorf("別の単元の AggregateAdminAnswersByUnit() = %+v, %v", noUnit, err)
	}
	noQuestion, err := qa.AggregateAdminAnswersByQuestion(ctx, users, others, day, day)
	if err != nil || len(noQuestion) != 0 {
		t.Errorf("別の単元の AggregateAdminAnswersByQuestion() = %+v, %v", noQuestion, err)
	}
	noUser, err := qa.AggregateAdminAnswersByUser(ctx, users, others, day, day)
	if err != nil || len(noUser) != 0 {
		t.Errorf("別の単元の AggregateAdminAnswersByUser() = %+v, %v", noUser, err)
	}
	noDate, err := qa.AggregateAdminAnswersByDate(ctx, users, others, day, day)
	if err != nil || len(noDate) != 0 {
		t.Errorf("別の単元の AggregateAdminAnswersByDate() = %+v, %v", noDate, err)
	}
	unitIDs, err := qa.FindUnitIDsAnsweredInPeriod(ctx, day, day)
	if err != nil || !slices.Equal(unitIDs, units) {
		t.Errorf("FindUnitIDsAnsweredInPeriod() = %v, %v", unitIDs, err)
	}
	userIDs, err := qa.FindUserIDsAnsweredSince(ctx, answeredAt)
	if err != nil || !slices.Equal(userIDs, users) {
		t.Errorf("FindUserIDsAnsweredSince() = %v, %v", userIDs, err)
	}
}
