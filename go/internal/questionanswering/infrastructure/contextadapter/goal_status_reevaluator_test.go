package contextadapter_test

import (
	"context"
	"errors"
	"testing"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/application"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/infrastructure/contextadapter"
	"github.com/yuta20253/edu-platform/go/internal/shared/testdb"
)

var _ application.GoalStatusReevaluator = (*contextadapter.GoalStatusReevaluator)(nil)

// completedTasks は、すべて完了の状態を返す TaskDirectory です。
type completedTasks struct{}

func (completedTasks) FindTaskStatusesByGoalID(
	context.Context, uint, bool,
) (goalmanagement.TaskStatusSet, error) {
	return goalmanagement.TaskStatusSet{"completed"}, nil
}

func TestGoalStatusReevaluator(t *testing.T) {
	e := newEnv(t)
	reevaluator := contextadapter.NewGoalStatusReevaluator(
		goalmanagement.NewContext(e.tx, completedTasks{}, nil))
	goalID := e.insert(t, testdb.Goals, map[string]any{"user_id": e.userID, "title": "目標"})

	if err := reevaluator.ReevaluateGoalStatus(t.Context(), goalID); err != nil {
		t.Fatalf("ReevaluateGoalStatus() error = %v", err)
	}

	var status int
	err := e.tx.Raw("SELECT status FROM goals WHERE id = ?", goalID).Scan(&status).Error
	if err != nil || status != 2 {
		t.Errorf("status = %d, err = %v, want 2", status, err)
	}

	err = reevaluator.ReevaluateGoalStatus(t.Context(), goalID+1)
	if !errors.Is(err, domain.ErrGoalNotFound) {
		t.Errorf("存在しない目標 error = %v, want ErrGoalNotFound", err)
	}
	if err := reevaluator.ReevaluateGoalStatus(canceled(), goalID); err == nil {
		t.Error("ReevaluateGoalStatus() error = nil, want error")
	}
}
