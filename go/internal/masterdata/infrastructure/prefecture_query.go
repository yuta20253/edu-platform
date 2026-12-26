package infrastructure

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// FindAllPrefectures は、都道府県を全件、id の昇順で返します。絞り込みを行いません。
func FindAllPrefectures(ctx context.Context, db *gorm.DB) ([]PrefectureRow, error) {
	var rows []PrefectureRow
	err := gormtx.DBFromContext(ctx, db).
		Model(&prefectureModel{}).
		Order("id").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("都道府県の取得に失敗しました: %w", err)
	}

	return rows, nil
}
