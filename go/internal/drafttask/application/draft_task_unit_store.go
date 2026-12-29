package application

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// DraftTaskUnitStore は、下書きタスクと単元の関連付けを永続化します。
type DraftTaskUnitStore struct {
	db *gorm.DB
}

// NewDraftTaskUnitStore は DraftTaskUnitStore を返します。
func NewDraftTaskUnitStore(db *gorm.DB) *DraftTaskUnitStore {
	return &DraftTaskUnitStore{db: db}
}

// FindUnitIDsByDraftTaskID は、下書きタスクに紐づく単元の識別子を返します。
func (s *DraftTaskUnitStore) FindUnitIDsByDraftTaskID(
	ctx context.Context, draftTaskID uint,
) (UnitIDSet, error) {
	var ids UnitIDSet
	err := gormtx.DBFromContext(ctx, s.db).Model(&DraftTaskUnit{}).
		Where("draft_task_id = ?", draftTaskID).Pluck("unit_id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("下書きタスクの単元の取得に失敗しました: %w", err)
	}

	return ids, nil
}

// Add は、下書きタスクに単元をまとめて関連付けます。unitIDs が空の場合は何もしません。
func (s *DraftTaskUnitStore) Add(
	ctx context.Context, draftTaskID uint, unitIDs UnitIDSet,
) error {
	if len(unitIDs) == 0 {
		return nil
	}

	links := make([]DraftTaskUnit, 0, len(unitIDs))
	for _, unitID := range unitIDs {
		links = append(links, DraftTaskUnit{DraftTaskID: draftTaskID, UnitID: unitID})
	}

	if err := gormtx.DBFromContext(ctx, s.db).Create(&links).Error; err != nil {
		return fmt.Errorf("下書きタスクの単元の追加に失敗しました: %w", err)
	}

	return nil
}
