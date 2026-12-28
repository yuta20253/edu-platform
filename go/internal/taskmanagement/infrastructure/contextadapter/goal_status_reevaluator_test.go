package contextadapter_test

import (
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"
	"github.com/yuta20253/edu-platform/go/internal/taskmanagement/infrastructure/contextadapter"
)

var _ application.GoalStatusReevaluator = (*contextadapter.GoalStatusReevaluator)(nil)

func TestGoalStatusReevaluator(t *testing.T) {
	e := newEnv(t)
	reevaluator := contextadapter.NewGoalStatusReevaluator(e.goals)
	goalID := e.goal(t, nil)

	if err := reevaluator.ReevaluateGoalStatus(t.Context(), goalID); err != nil {
		t.Fatalf("ReevaluateGoalStatus() error = %v", err)
	}

	var status int
	err := e.tx.Raw("SELECT status FROM goals WHERE id = ?", goalID).Scan(&status).Error
	if err != nil || status != 2 {
		t.Errorf("status = %d, err = %v, want 2", status, err)
	}

	if err := reevaluator.ReevaluateGoalStatus(canceled(), goalID); err == nil {
		t.Error("ReevaluateGoalStatus() error = nil, want error")
	}
}
