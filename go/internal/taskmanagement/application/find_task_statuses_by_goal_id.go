package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction"
)

// Service は、task-management が他Contextへ公開する操作を持ちます。
type Service struct {
	tx          transaction.TransactionManager
	tasks       *TaskStore
	links       *TaskUnitLinkStore
	reevaluator GoalStatusReevaluator
}

// NewService は Service を返します。
func NewService(
	tx transaction.TransactionManager,
	tasks *TaskStore,
	links *TaskUnitLinkStore,
	reevaluator GoalStatusReevaluator,
) *Service {
	return &Service{tx: tx, tasks: tasks, links: links, reevaluator: reevaluator}
}

// FindTaskStatusesByGoalID は、目標に紐づくタスクの状態の名前を、タスクごとに1件ずつ返します。
// 該当が無い場合は空のスライスです。
// forUpdate が真のときは対象の行を排他ロックするため、呼び出し側のトランザクションの内側で呼びます。
func (s *Service) FindTaskStatusesByGoalID(
	ctx context.Context, goalID uint, forUpdate bool,
) ([]string, error) {
	statuses, err := s.tasks.FindStatusesByGoalID(ctx, goalID, forUpdate)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(statuses))
	for _, status := range statuses {
		names = append(names, status.String())
	}

	return names, nil
}
