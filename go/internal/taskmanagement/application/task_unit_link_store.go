package application

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// TaskUnitLinkStore は、タスクと単元の紐づきの永続化を担います。
type TaskUnitLinkStore struct {
	db *gorm.DB
}

// NewTaskUnitLinkStore は TaskUnitLinkStore を返します。
func NewTaskUnitLinkStore(db *gorm.DB) *TaskUnitLinkStore {
	return &TaskUnitLinkStore{db: db}
}

// FindUnitIDsByTaskID は、タスクに紐づく単元の識別子を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//
// 戻り値:
//   - UnitIDSet: 単元の識別子の集合
//   - error: 失敗の内容
func (s *TaskUnitLinkStore) FindUnitIDsByTaskID(
	ctx context.Context, taskID uint,
) (UnitIDSet, error) {
	var ids []uint
	err := gormtx.DBFromContext(ctx, s.db).Model(&TaskUnitLink{}).
		Where("task_id = ?", taskID).Pluck("unit_id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("タスクの単元の取得に失敗しました: %w", err)
	}

	return NewUnitIDSet(ids), nil
}

// Add は、タスクに単元を紐づけます。
//
// 概要:
// unitIDs が空の場合は何もしません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - error: 失敗の内容
func (s *TaskUnitLinkStore) Add(ctx context.Context, taskID uint, unitIDs UnitIDSet) error {
	if len(unitIDs) == 0 {
		return nil
	}

	links := make([]TaskUnitLink, 0, len(unitIDs))
	for _, unitID := range unitIDs.Slice() {
		links = append(links, TaskUnitLink{TaskID: taskID, UnitID: unitID})
	}
	if err := gormtx.DBFromContext(ctx, s.db).Create(&links).Error; err != nil {
		return fmt.Errorf("タスクの単元の追加に失敗しました: %w", err)
	}

	return nil
}

// Remove は、タスクから単元の紐づきを削除します。
//
// 概要:
// unitIDs が空の場合は何もしません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - taskID: タスクの識別子
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - error: 失敗の内容
func (s *TaskUnitLinkStore) Remove(ctx context.Context, taskID uint, unitIDs UnitIDSet) error {
	if len(unitIDs) == 0 {
		return nil
	}

	err := gormtx.DBFromContext(ctx, s.db).
		Where("task_id = ? AND unit_id IN ?", taskID, unitIDs.Slice()).
		Delete(&TaskUnitLink{}).Error
	if err != nil {
		return fmt.Errorf("タスクの単元の削除に失敗しました: %w", err)
	}

	return nil
}
