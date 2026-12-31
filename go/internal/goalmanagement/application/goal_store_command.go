package application

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// Create は、目標を未着手の状態で作成します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - goal: 作成する目標
//
// 戻り値:
//   - error: 失敗の内容
func (s *GoalStore) Create(ctx context.Context, goal *Goal) error {
	goal.Status = GoalStatusNotStarted

	return s.write(ctx, "目標の作成に失敗しました", func(tx *gorm.DB) error {
		return tx.Create(goal).Error
	})
}

// Update は、目標の title・description・due_date を更新します。
//
// 概要:
// goal の識別子と所有者に一致する目標が対象です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - goal: 更新後の値を持つ目標
//
// 戻り値:
//   - error: 失敗の内容
func (s *GoalStore) Update(ctx context.Context, goal *Goal) error {
	return s.write(ctx, "目標の更新に失敗しました", func(tx *gorm.DB) error {
		// Select で列を指定して、description が nil のときも NULL を書き込む
		return tx.Model(&Goal{}).
			Where("id = ? AND user_id = ?", goal.ID, goal.UserID).
			Select("title", "description", "due_date").
			Updates(goal).Error
	})
}

// UpdateStatus は、目標の status を更新します。
//
// 概要:
// updated_at も更新します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 目標の識別子
//   - status: 更新後の状態
//
// 戻り値:
//   - error: 失敗の内容
func (s *GoalStore) UpdateStatus(ctx context.Context, id uint, status GoalStatus) error {
	return s.write(ctx, "目標の状態の更新に失敗しました", func(tx *gorm.DB) error {
		return tx.Model(&Goal{}).Where("id = ?", id).Update("status", status).Error
	})
}

// SoftDelete は、目標を論理削除します。
//
// 概要:
// 紐づくタスクは変更しません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 目標の識別子
//
// 戻り値:
//   - error: 失敗の内容
func (s *GoalStore) SoftDelete(ctx context.Context, id uint) error {
	return s.write(ctx, "目標の削除に失敗しました", func(tx *gorm.DB) error {
		now := time.Now().UTC()

		return tx.Model(&Goal{}).Where("id = ?", id).
			UpdateColumns(map[string]any{"deleted_at": now, "updated_at": now}).Error
	})
}

// write は、fn をトランザクションで実行します。
//
// 概要:
// 開始・クエリ・コミットのどの失敗にも、message を付けて返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - message: 失敗に付けるメッセージ
//   - fn: 実行する処理
//
// 戻り値:
//   - error: 失敗の内容
func (s *GoalStore) write(ctx context.Context, message string, fn func(tx *gorm.DB) error) error {
	err := gormtx.RunInTx(ctx, s.db, func(_ context.Context, tx *gorm.DB) error {
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("%s: %w", message, err)
	}

	return nil
}
