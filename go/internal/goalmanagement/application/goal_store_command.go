package application

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// Create は、目標を未着手の状態で作成します。
func (s *GoalStore) Create(ctx context.Context, goal *Goal) error {
	goal.Status = GoalStatusNotStarted

	return gormtx.RunInTx(ctx, s.db, func(_ context.Context, tx *gorm.DB) error {
		if err := tx.Create(goal).Error; err != nil {
			return fmt.Errorf("目標の作成に失敗しました: %w", err)
		}

		return nil
	})
}

// Update は、goal の識別子と所有者に一致する目標の title・description・due_date を更新します。
func (s *GoalStore) Update(ctx context.Context, goal *Goal) error {
	return gormtx.RunInTx(ctx, s.db, func(_ context.Context, tx *gorm.DB) error {
		// Select で列を指定して、description が nil のときも NULL を書き込む
		err := tx.Model(&Goal{}).
			Where("id = ? AND user_id = ?", goal.ID, goal.UserID).
			Select("title", "description", "due_date").
			Updates(goal).Error
		if err != nil {
			return fmt.Errorf("目標の更新に失敗しました: %w", err)
		}

		return nil
	})
}

// UpdateStatus は、目標の status を更新します。updated_at も更新します。
func (s *GoalStore) UpdateStatus(ctx context.Context, id uint, status GoalStatus) error {
	return gormtx.RunInTx(ctx, s.db, func(_ context.Context, tx *gorm.DB) error {
		err := tx.Model(&Goal{}).Where("id = ?", id).Update("status", status).Error
		if err != nil {
			return fmt.Errorf("目標の状態の更新に失敗しました: %w", err)
		}

		return nil
	})
}

// SoftDelete は、目標を論理削除します。紐づくタスクは変更しません。
func (s *GoalStore) SoftDelete(ctx context.Context, id uint) error {
	return gormtx.RunInTx(ctx, s.db, func(_ context.Context, tx *gorm.DB) error {
		now := time.Now().UTC()
		err := tx.Model(&Goal{}).Where("id = ?", id).
			UpdateColumns(map[string]any{"deleted_at": now, "updated_at": now}).Error
		if err != nil {
			return fmt.Errorf("目標の削除に失敗しました: %w", err)
		}

		return nil
	})
}
