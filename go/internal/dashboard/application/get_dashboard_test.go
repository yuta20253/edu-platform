package application_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/dashboard/application"
)

// fakeGoals は、呼び出しを記録して、決まった目標を返す GoalSummaryDirectory です。
type fakeGoals struct {
	goals   []application.GoalSummary
	err     error
	userIDs []uint
	limits  []int
}

func (f *fakeGoals) FindGoalsByEarliestDueDate(
	_ context.Context, userID uint, limit int,
) ([]application.GoalSummary, error) {
	f.userIDs = append(f.userIDs, userID)
	f.limits = append(f.limits, limit)

	return f.goals, f.err
}

// fakeAnswers は、呼び出しを記録して、決まった件数を返す TodayAnswerCountDirectory です。
type fakeAnswers struct {
	count   int
	err     error
	userIDs []uint
}

func (f *fakeAnswers) FindTodayAnswerCount(_ context.Context, userID uint) (int, error) {
	f.userIDs = append(f.userIDs, userID)

	return f.count, f.err
}

func TestService_GetDashboard(t *testing.T) {
	t.Run("結果をまとめる", assertCombined)
	t.Run("目標0件は空のスライス", assertNoGoals)
	t.Run("limitと識別子を渡す", assertArguments)
	t.Run("件数の失敗は0", assertCountFailure)
	t.Run("目標の失敗はエラー", assertGoalsFailure)
}

func getDashboard(
	t *testing.T, goals *fakeGoals, answers *fakeAnswers,
) (*application.DashboardData, string) {
	t.Helper()

	var log bytes.Buffer
	service := application.NewService(goals, answers, slog.New(slog.NewTextHandler(&log, nil)))

	got, err := service.GetDashboard(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetDashboard() error = %v", err)
	}

	return got, log.String()
}

func someGoals() []application.GoalSummary {
	return []application.GoalSummary{{ID: 1, Title: "目標"}, {ID: 2, Title: "次の目標"}}
}

func assertCombined(t *testing.T) {
	got, log := getDashboard(t, &fakeGoals{goals: someGoals()}, &fakeAnswers{count: 3})

	want := &application.DashboardData{Goals: someGoals(), TodayAnswerCount: 3}
	if !reflect.DeepEqual(got, want) || log != "" {
		t.Errorf("GetDashboard() = %+v (log=%q), want %+v", got, log, want)
	}
}

func assertNoGoals(t *testing.T) {
	got, _ := getDashboard(t, &fakeGoals{}, &fakeAnswers{count: 3})

	if got.Goals == nil || len(got.Goals) != 0 || got.TodayAnswerCount != 3 {
		t.Errorf("GetDashboard() = %#v, want 空のスライスと3件", got)
	}
}

func assertArguments(t *testing.T) {
	goals, answers := &fakeGoals{}, &fakeAnswers{}

	getDashboard(t, goals, answers)

	if !reflect.DeepEqual(goals.limits, []int{5}) || !reflect.DeepEqual(goals.userIDs, []uint{7}) {
		t.Errorf("limits = %v, userIDs = %v", goals.limits, goals.userIDs)
	}
	if !reflect.DeepEqual(answers.userIDs, []uint{7}) {
		t.Errorf("件数の userIDs = %v", answers.userIDs)
	}
}

func assertCountFailure(t *testing.T) {
	answers := &fakeAnswers{count: 9, err: errors.New("redisに接続できません")}

	got, log := getDashboard(t, &fakeGoals{goals: someGoals()}, answers)

	if got.TodayAnswerCount != 0 || !reflect.DeepEqual(got.Goals, someGoals()) {
		t.Errorf("GetDashboard() = %+v", got)
	}
	if !strings.Contains(log, "level=ERROR") || !strings.Contains(log, "redisに接続できません") ||
		!strings.Contains(log, "user_id=7") {
		t.Errorf("log = %q", log)
	}
}

func assertGoalsFailure(t *testing.T) {
	cause := errors.New("DBに接続できません")
	answers := &fakeAnswers{}
	service := application.NewService(
		&fakeGoals{err: cause}, answers, slog.New(slog.DiscardHandler))

	got, err := service.GetDashboard(context.Background(), 7)

	if got != nil || !errors.Is(err, cause) {
		t.Errorf("GetDashboard() = %v, %v, want %v", got, err, cause)
	}
	if len(answers.userIDs) != 0 {
		t.Errorf("件数の取得を呼びました: %v", answers.userIDs)
	}
}
