package application

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// TaskStore は、タスクの永続化を担います。
type TaskStore struct {
	db *gorm.DB
}

// NewTaskStore は TaskStore を返します。
func NewTaskStore(db *gorm.DB) *TaskStore {
	return &TaskStore{db: db}
}

// FindStatusesByGoalID は、目標に紐づく削除されていないタスクの状態を返します。所有者では絞り込みません。
// forUpdate が真のときは対象の行を排他ロックするため、呼び出し側のトランザクションの内側で呼びます。
func (s *TaskStore) FindStatusesByGoalID(
	ctx context.Context, goalID uint, forUpdate bool,
) ([]TaskStatus, error) {
	query := gormtx.DBFromContext(ctx, s.db).Model(&Task{}).Where("goal_id = ?", goalID)
	if forUpdate {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}

	var statuses []TaskStatus
	if err := query.Pluck("status", &statuses).Error; err != nil {
		return nil, fmt.Errorf("タスクの状態の取得に失敗しました: %w", err)
	}

	return statuses, nil
}
