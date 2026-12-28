package application_test

import (
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
)

// validGoal は、検証を通る目標を返します。
func validGoal(t *testing.T) application.Goal {
	t.Helper()

	return application.Goal{Title: "目標", DueDate: mustDueDate(t, "2026-12-27")}
}

// requireValidationErrors は、Validate の結果が want のすべてを含み、ほかを含まないことを確かめます。
func requireValidationErrors(t *testing.T, err error, want ...error) {
	t.Helper()

	all := []error{
		application.ErrTitleRequired, application.ErrDueDateRequired,
		application.ErrInvalidGoalStatus,
	}
	for _, target := range all {
		wanted := false
		for _, w := range want {
			wanted = wanted || errors.Is(target, w)
		}
		if errors.Is(err, target) != wanted {
			t.Errorf("errors.Is(%v, %v) = %v, want %v", err, target, !wanted, wanted)
		}
	}
}

func TestGoal_Validate(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(g *application.Goal)
		want   []error
	}{
		{name: "タイトルが空", mutate: func(g *application.Goal) { g.Title = "" },
			want: []error{application.ErrTitleRequired}},
		{name: "タイトルが空白だけ", mutate: func(g *application.Goal) { g.Title = " \t　\n" },
			want: []error{application.ErrTitleRequired}},
		{name: "期限が未設定", mutate: func(g *application.Goal) { g.DueDate = application.DueDate{} },
			want: []error{application.ErrDueDateRequired}},
		{name: "状態が範囲外", mutate: func(g *application.Goal) { g.Status = 3 },
			want: []error{application.ErrInvalidGoalStatus}},
		{name: "複数の失敗をまとめて返す", mutate: func(g *application.Goal) {
			g.Title, g.DueDate = "", application.DueDate{}
		}, want: []error{application.ErrTitleRequired, application.ErrDueDateRequired}},
		{name: "すべて妥当", mutate: func(*application.Goal) {}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := validGoal(t)
			tt.mutate(&g)

			err := g.Validate()
			if len(tt.want) == 0 && err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
			requireValidationErrors(t, err, tt.want...)
		})
	}
}

func TestGoal_CanDelete(t *testing.T) {
	tests := []struct {
		name     string
		statuses application.TaskStatusSet
		want     error
	}{
		{name: "すべて未着手", statuses: application.TaskStatusSet{"not_started", "not_started"}},
		{name: "タスクが0件", statuses: application.TaskStatusSet{}},
		{name: "進行中がある", statuses: application.TaskStatusSet{"not_started", "in_progress"},
			want: application.ErrGoalHasActiveTasks},
		{name: "完了がある", statuses: application.TaskStatusSet{"completed"},
			want: application.ErrGoalHasActiveTasks},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validGoal(t).CanDelete(tt.statuses); !errors.Is(err, tt.want) {
				t.Errorf("CanDelete(%v) = %v, want %v", tt.statuses, err, tt.want)
			}
		})
	}
}

func TestGoal_DecideStatus(t *testing.T) {
	policy := application.NewGoalStatusPolicy()
	for _, statuses := range []application.TaskStatusSet{
		nil, {"completed"}, {"in_progress"}, {"completed", "not_started"}, {"not_started"},
	} {
		if got, want := validGoal(t).DecideStatus(statuses), policy.Decide(statuses); got != want {
			t.Errorf("DecideStatus(%v) = %v, want %v", statuses, got, want)
		}
	}
}

func TestGoal_ApplyStatus(t *testing.T) {
	g := validGoal(t)

	g.ApplyStatus(application.GoalStatusCompleted)

	if g.Status != application.GoalStatusCompleted {
		t.Errorf("Status = %v, want completed", g.Status)
	}
}
