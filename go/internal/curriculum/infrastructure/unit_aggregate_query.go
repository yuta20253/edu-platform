package infrastructure

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// idCount は、識別子ごとの集計の1行です。
type idCount struct {
	ID    uint
	Count int64
}

func countMap(rows []idCount) map[uint]int64 {
	counts := make(map[uint]int64, len(rows))
	for _, r := range rows {
		counts[r.ID] = r.Count
	}

	return counts
}

// CountUnitsGroupedByCourseID は、コースごとの論理削除されていない単元の件数を返します。
// 単元が無いコースは含みません。
func CountUnitsGroupedByCourseID(
	ctx context.Context, db *gorm.DB, courseIDs []uint,
) (map[uint]int64, error) {
	var rows []idCount
	err := gormtx.DBFromContext(ctx, db).
		Table("units").
		Select("course_id AS id, COUNT(*) AS count").
		Where("course_id IN ? AND deleted_at IS NULL", courseIDs).
		Group("course_id").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("コースごとの単元数の取得に失敗しました: %w", err)
	}

	return countMap(rows), nil
}

// FindCourseAndUnitIDsBySubjectID は、教科に属する論理削除されていないコースと、
// その論理削除されていない単元の識別子を返します。該当が無ければ空のスライスです。
func FindCourseAndUnitIDsBySubjectID(
	ctx context.Context, db *gorm.DB, subjectID uint,
) ([]uint, []uint, error) {
	conn := gormtx.DBFromContext(ctx, db)

	courseIDs := []uint{}
	err := conn.Table("courses").
		Where("subject_id = ? AND deleted_at IS NULL", subjectID).
		Order("id ASC").
		Pluck("id", &courseIDs).Error
	if err != nil {
		return nil, nil, fmt.Errorf("教科のコースの取得に失敗しました: %w", err)
	}

	unitIDs := []uint{}
	err = conn.Table("units").
		Where("course_id IN ? AND deleted_at IS NULL", courseIDs).
		Order("id ASC").
		Pluck("id", &unitIDs).Error
	if err != nil {
		return nil, nil, fmt.Errorf("教科の単元の取得に失敗しました: %w", err)
	}

	return courseIDs, unitIDs, nil
}

// activeUnits は、単元もコースも論理削除されていない単元の検索の土台を返します。
func activeUnits(ctx context.Context, db *gorm.DB) *gorm.DB {
	return gormtx.DBFromContext(ctx, db).
		Table("units").
		Joins(joinCourses).
		Where("units.deleted_at IS NULL AND courses.deleted_at IS NULL")
}

// CountActiveUnits は、単元もコースも論理削除されていない単元の件数を返します。
func CountActiveUnits(ctx context.Context, db *gorm.DB) (int64, error) {
	var n int64
	if err := activeUnits(ctx, db).Count(&n).Error; err != nil {
		return 0, fmt.Errorf("単元の総数の取得に失敗しました: %w", err)
	}

	return n, nil
}

// FindUnitIDsWithQuestions は、論理削除されていない問題を持つ、有効な単元の識別子を返します。
func FindUnitIDsWithQuestions(ctx context.Context, db *gorm.DB) ([]uint, error) {
	ids := []uint{}
	err := activeUnits(ctx, db).
		Joins("JOIN questions ON questions.unit_id = units.id").
		Where("questions.deleted_at IS NULL").
		Distinct().
		Order("units.id ASC").
		Pluck("units.id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("問題を持つ単元の取得に失敗しました: %w", err)
	}

	return ids, nil
}
