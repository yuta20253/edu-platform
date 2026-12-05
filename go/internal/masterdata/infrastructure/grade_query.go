package infrastructure

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// FindGradesByHighSchoolID は、指定された高校に属する学年を year 昇順で返します。
func FindGradesByHighSchoolID(
	ctx context.Context,
	db *gorm.DB,
	highSchoolID uint,
) ([]GradeRow, error) {
	var rows []GradeRow
	err := gormtx.DBFromContext(ctx, db).
		Model(&gradeModel{}).
		Where("high_school_id = ?", highSchoolID).
		Order("year ASC").
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("高校に属する学年の取得に失敗しました: %w", err)
	}

	return rows, nil
}

// FindGradesByIDs は、識別子の集合に一致する学年を返します。
func FindGradesByIDs(ctx context.Context, db *gorm.DB, ids []uint) ([]GradeRow, error) {
	var rows []GradeRow
	err := gormtx.DBFromContext(ctx, db).
		Model(&gradeModel{}).
		Where("id IN ?", ids).
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("学年の取得に失敗しました: %w", err)
	}

	return rows, nil
}

// FindGradeIDsByYear は、指定された年次を持つ学年の識別子を返します。学校で絞り込みません。
func FindGradeIDsByYear(ctx context.Context, db *gorm.DB, year int) ([]uint, error) {
	// 0件でも nil ではなく空スライスを返す
	ids := []uint{}
	err := gormtx.DBFromContext(ctx, db).
		Model(&gradeModel{}).
		Where("year = ?", year).
		Pluck("id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("年次による学年の識別子の取得に失敗しました: %w", err)
	}

	return ids, nil
}
