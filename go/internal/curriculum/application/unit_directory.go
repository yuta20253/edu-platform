package application

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

// ExistsAllUnits は、unitIDs の単元がすべて存在するかを返します。論理削除済みも存在するとみなします。
// 空の場合は true です。unitIDs に重複があると false になります。
func (s *Service) ExistsAllUnits(ctx context.Context, unitIDs []uint) (bool, error) {
	if len(unitIDs) == 0 {
		return true, nil
	}

	n, err := infrastructure.CountUnitsByIDs(ctx, s.db, unitIDs)
	if err != nil {
		return false, fmt.Errorf("単元の存在確認に失敗しました: %w", err)
	}

	return n == int64(len(unitIDs)), nil
}

// FindUnitsByIDs は、unitIDs の単元の情報を返します。存在しない識別子は含みません。
func (s *Service) FindUnitsByIDs(ctx context.Context, unitIDs []uint) ([]UnitInfo, error) {
	rows, err := infrastructure.FindUnitsByIDs(ctx, s.db, unitIDs)
	if err != nil {
		return nil, fmt.Errorf("単元の情報の取得に失敗しました: %w", err)
	}

	units := make([]UnitInfo, 0, len(rows))
	for _, r := range rows {
		units = append(units, UnitInfo{
			ID: r.ID, CourseID: r.CourseID, UnitName: r.UnitName,
			CourseLevelNumber: r.LevelNumber, CourseLevelName: r.LevelName,
		})
	}

	return units, nil
}
