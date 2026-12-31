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

// FindByIDAndUserID は、userID が持つ下書きタスクを返します。
//
// 概要:
// 論理削除済みの行も返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 下書きタスクの識別子
//   - userID: 操作者の識別子
//
// 戻り値:
//   - *DraftTask: 下書きタスク
//   - error: 失敗の内容
//
// エラー:
//   - ErrDraftTaskNotFound: 下書きタスクが無いか、他のユーザーのものである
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

// Create は、下書きタスクを作成します。
//
// 概要:
// 未着手、見積時間0、完了日時と削除日時なしで作成します。
// これらの項目は draftTask の値を上書きします。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - draftTask: 作成する下書きタスク
//
// 戻り値:
//   - error: 失敗の内容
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
