package infrastructure

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// FindGradesByHighSchoolID は、指定された高校に属する学年を year の昇順で返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - highSchoolID: 高校の識別子
//
// 戻り値:
//   - []GradeRow: 学年の行
//   - error: 失敗の内容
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
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - ids: 学年の識別子の集合
//
// 戻り値:
//   - []GradeRow: 学年の行
//   - error: 失敗の内容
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

// FindGradeIDsByYear は、指定された年次を持つ学年の識別子を返します。
//
// 概要:
// 学校で絞り込みません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - year: 年次
//
// 戻り値:
//   - []uint: 学年の識別子。0件の場合も nil ではなく空スライス
//   - error: 失敗の内容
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
