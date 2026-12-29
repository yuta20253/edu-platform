package gormrepo

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

type questionHistoryRepository struct {
	db *gorm.DB
}

// NewQuestionHistoryRepository は QuestionHistoryRepository を返します。
func NewQuestionHistoryRepository(db *gorm.DB) repository.QuestionHistoryRepository {
	return &questionHistoryRepository{db: db}
}

// FindStartedUnitIDs は、利用者がタスクで解答した単元の識別子の集合を返します。
func (r *questionHistoryRepository) FindStartedUnitIDs(
	ctx context.Context, userID, taskID uint,
) (valueobject.UnitIDSet, error) {
	var ids []uint
	err := gormtx.DBFromContext(ctx, r.db).Model(&questionHistoryModel{}).
		Where("user_id = ? AND task_id = ?", userID, taskID).
		Distinct().Pluck("unit_id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("解答した単元の取得に失敗しました: %w", err)
	}

	return valueobject.NewUnitIDSet(ids), nil
}
