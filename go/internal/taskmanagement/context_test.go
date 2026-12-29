package taskmanagement_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement"
)

// stubUnits と stubStarted は、組み立てに渡すだけの参照先です。
type stubUnits struct{}

func (stubUnits) ExistsAll(context.Context, taskmanagement.UnitIDSet) (bool, error) {
	return true, nil
}

func (stubUnits) FindUnitsByIDs(
	context.Context, taskmanagement.UnitIDSet,
) ([]taskmanagement.UnitRef, error) {
	return nil, nil
}

func (stubUnits) FindUnitsWithSubjectsByIDs(
	context.Context, taskmanagement.UnitIDSet,
) ([]taskmanagement.UnitRef, error) {
	return nil, nil
}

type stubStarted struct{}

func (stubStarted) FindStartedUnitIDsByTaskID(
	context.Context, uint, uint,
) (taskmanagement.UnitIDSet, error) {
	return taskmanagement.NewUnitIDSet(nil), nil
}

var (
	_ taskmanagement.UnitDirectory        = stubUnits{}
	_ taskmanagement.StartedUnitDirectory = stubStarted{}
)

// lateTasks は、goal-management に渡す TaskDirectory です。組み立ての後に context を差し込みます。
type lateTasks struct{ context *taskmanagement.Context }

func (d *lateTasks) FindTaskStatusesByGoalID(
	ctx context.Context, goalID uint, forUpdate bool,
) (goalmanagement.TaskStatusSet, error) {
	statuses, err := d.context.FindTaskStatusesByGoalID(ctx, goalID, forUpdate)

	return goalmanagement.TaskStatusSet(statuses), err
}

type env struct {
	context                              *taskmanagement.Context
	tx                                   *gorm.DB
	userID, otherID, goalID, taskID, uID uint
}

func newEnv(t *testing.T) env {
	t.Helper()

	db := testdb.Open(t)
	testdb.CreateTables(t, db, testdb.TaskUnits)
	tx := testdb.Begin(t, db)
	student := func() uint {
		suffix := testdb.Unique(t)

		return testdb.Insert(t, tx, testdb.Users, map[string]any{
			"email": "task" + suffix + "@example.com", "encrypted_password": "x",
			"jti": "jti-" + suffix,
		})
	}

	tasks := &lateTasks{}
	goals := goalmanagement.NewContext(tx, tasks, nil)
	tasks.context = taskmanagement.NewContext(tx, goals, stubUnits{}, stubStarted{})

	e := env{context: tasks.context, tx: tx, userID: student(), otherID: student()}
	e.goalID = testdb.Insert(t, tx, testdb.Goals,
		map[string]any{"user_id": e.userID, "title": "目標"})
	e.taskID = testdb.Insert(t, tx, testdb.Tasks, map[string]any{
		"user_id": e.userID, "goal_id": e.goalID, "title": "タスク", "content": "内容",
		"due_date": "2026-12-10",
	})
	subject := testdb.Insert(t, tx, testdb.Subjects,
		map[string]any{"name": "教科" + testdb.Unique(t)})
	course := testdb.Insert(t, tx, testdb.Courses,
		map[string]any{"subject_id": subject, "level_name": "標準"})
	e.uID = testdb.Insert(t, tx, testdb.Units,
		map[string]any{"course_id": course, "unit_name": "単元"})
	testdb.Insert(t, tx, testdb.TaskUnits,
		map[string]any{"task_id": e.taskID, "unit_id": e.uID})

	return e
}

func (e env) goalStatus(t *testing.T) int {
	t.Helper()

	var status int
	if err := e.tx.Raw("SELECT status FROM goals WHERE id = ?", e.goalID).
		Scan(&status).Error; err != nil {
		t.Fatalf("目標の状態の取得に失敗しました: %v", err)
	}

	return status
}

func TestContext_FindTaskStatusesByGoalID(t *testing.T) {
	e := newEnv(t)

	got, err := e.context.FindTaskStatusesByGoalID(t.Context(), e.goalID, false)
	if err != nil {
		t.Fatalf("FindTaskStatusesByGoalID() error = %v", err)
	}
	if want := []string{"not_started"}; !slices.Equal(got, want) {
		t.Errorf("FindTaskStatusesByGoalID() = %v, want %v", got, want)
	}
}

func TestContext_PublicOperations(t *testing.T) {
	t.Run("状態の変更", assertStatusOperations)
	t.Run("参照", assertReferenceOperations)
	t.Run("件数と期間", assertStatsOperations)
	t.Run("ルートの登録", assertRoutesRegistered)
}

func assertStatusOperations(t *testing.T) {
	e := newEnv(t)

	status, err := e.context.StartTask(t.Context(), e.taskID)
	if err != nil || status != taskmanagement.TaskStatusInProgress {
		t.Fatalf("StartTask() = %v, %v", status, err)
	}
	if got := e.goalStatus(t); got != 1 {
		t.Errorf("目標の状態 = %d, want 1", got)
	}

	err = e.context.UpdateTaskStatus(t.Context(), e.taskID, taskmanagement.TaskStatusCompleted)
	if err != nil {
		t.Fatalf("UpdateTaskStatus() error = %v", err)
	}
	ref, err := e.context.FindTask(t.Context(), e.taskID, e.userID)
	if err != nil || !ref.AlreadyCompleted || ref.GoalID == nil || *ref.GoalID != e.goalID {
		t.Errorf("FindTask() = %+v, %v", ref, err)
	}
	// 完了の後は着手にしても状態を変えない
	status, err = e.context.StartTask(t.Context(), e.taskID)
	if err != nil || status != taskmanagement.TaskStatusCompleted {
		t.Errorf("StartTask() = %v, %v", status, err)
	}
	err = e.context.UpdateTaskStatus(t.Context(), e.taskID, taskmanagement.TaskStatusNotStarted)
	if err != nil {
		t.Errorf("UpdateTaskStatus() error = %v", err)
	}
}

func assertReferenceOperations(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()

	if err := e.context.VerifyTaskUnit(ctx, e.taskID, e.uID, e.userID); err != nil {
		t.Errorf("VerifyTaskUnit() error = %v", err)
	}
	err := e.context.VerifyTaskUnit(ctx, e.taskID, 0, e.userID)
	if !errors.Is(err, taskmanagement.ErrTaskUnitNotLinked) {
		t.Errorf("VerifyTaskUnit() error = %v, want ErrTaskUnitNotLinked", err)
	}
	var ref taskmanagement.TaskRef
	ref, err = e.context.FindTask(ctx, e.taskID, e.otherID)
	if !errors.Is(err, taskmanagement.ErrTaskNotFound) {
		t.Errorf("FindTask() = %+v, %v, want ErrTaskNotFound", ref, err)
	}
	ids, err := e.context.FindTaskUnitIDs(ctx, e.taskID)
	if err != nil || !slices.Equal(ids, []uint{e.uID}) {
		t.Errorf("FindTaskUnitIDs() = %v, %v", ids, err)
	}
}

func assertStatsOperations(t *testing.T) {
	e := newEnv(t)
	ctx := t.Context()
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	want := taskmanagement.TaskCountStats{Total: 1}

	if got, err := e.context.CountTasks(ctx, e.userID); err != nil || got != want {
		t.Errorf("CountTasks() = %+v, %v", got, err)
	}
	got, err := e.context.CountTasksByDueDate(ctx, e.userID, day(1), day(31))
	if err != nil || got != want {
		t.Errorf("CountTasksByDueDate() = %+v, %v", got, err)
	}
	got, err = e.context.CountTasksForUsers(ctx, []uint{e.userID, e.otherID})
	if err != nil || got != want {
		t.Errorf("CountTasksForUsers() = %+v, %v", got, err)
	}
	schedules, err := e.context.FindTasksInPeriod(ctx, e.userID, day(1), day(31))
	wantSchedules := []taskmanagement.TaskSchedule{
		{ID: e.taskID, Title: "タスク", DueDate: day(10), Status: "not_started"},
	}
	if err != nil || !slices.Equal(schedules, wantSchedules) {
		t.Errorf("FindTasksInPeriod() = %+v, %v", schedules, err)
	}
}

func assertRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	noop := func(*gin.Context) {}

	newEnv(t).context.RegisterRoutes(router.Group("/api/v1"), noop, noop)

	if got := len(router.Routes()); got != 4 {
		t.Errorf("ルートの数 = %d, want 4", got)
	}
}
