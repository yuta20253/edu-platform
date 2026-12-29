package application

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// DraftTaskStore は、下書きタスクを永続化します。
type DraftTaskStore struct {
	db *gorm.DB
}

// NewDraftTaskStore は DraftTaskStore を返します。
func NewDraftTaskStore(db *gorm.DB) *DraftTaskStore {
	return &DraftTaskStore{db: db}
}

// FindByIDAndUserID は、userID が持つ下書きタスクを返します。論理削除済みの行も返します。
// 無い場合と他のユーザーのものである場合は ErrDraftTaskNotFound です。
func (s *DraftTaskStore) FindByIDAndUserID(
	ctx context.Context, id, userID uint,
) (*DraftTask, error) {
	var draftTask DraftTask
	err := gormtx.DBFromContext(ctx, s.db).
		Where("id = ? AND user_id = ?", id, userID).Take(&draftTask).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrDraftTaskNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("下書きタスクの取得に失敗しました: %w", err)
	}

	return &draftTask, nil
}

// Create は、下書きタスクを未着手、見積時間0、完了日時と削除日時なしで作成します。
func (s *DraftTaskStore) Create(ctx context.Context, draftTask *DraftTask) error {
	estimatedTime := 0
	draftTask.Status = DraftTaskStatusNotStarted
	draftTask.EstimatedTime = &estimatedTime
	draftTask.CompletedAt = nil
	draftTask.DeletedAt = nil

	if err := gormtx.DBFromContext(ctx, s.db).Create(draftTask).Error; err != nil {
		return fmt.Errorf("下書きタスクの作成に失敗しました: %w", err)
	}

	return nil
}
