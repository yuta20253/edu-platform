package infrastructure

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// CountActiveQuestions は、論理削除されていない問題の総数を返します。
//
// 概要:
// 単元・コースの削除は見ません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//
// 戻り値:
//   - int64: 問題の総数
//   - error: 失敗の内容
func CountActiveQuestions(ctx context.Context, db *gorm.DB) (int64, error) {
	var n int64
	err := gormtx.DBFromContext(ctx, db).
		Model(&QuestionRow{}).
		Where("deleted_at IS NULL").
		Count(&n).Error
	if err != nil {
		return 0, fmt.Errorf("問題の総数の取得に失敗しました: %w", err)
	}

	return n, nil
}

// CountQuestionsByUnitIDs は、単元の集合に属する、論理削除されていない問題の件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - int64: 問題の件数
//   - error: 失敗の内容
func CountQuestionsByUnitIDs(ctx context.Context, db *gorm.DB, unitIDs []uint) (int64, error) {
	var n int64
	err := gormtx.DBFromContext(ctx, db).
		Model(&QuestionRow{}).
		Where("unit_id IN ? AND deleted_at IS NULL", unitIDs).
		Count(&n).Error
	if err != nil {
		return 0, fmt.Errorf("単元の問題数の取得に失敗しました: %w", err)
	}

	return n, nil
}

// CountQuestionsGroupedByCourseID は、コースごとの問題の件数を返します。
//
// 概要:
// 論理削除された単元・問題は数えません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - courseIDs: コースの識別子の集合
//
// 戻り値:
//   - map[uint]int64: コースごとの件数。問題が無いコースは含まない
//   - error: 失敗の内容
func CountQuestionsGroupedByCourseID(
	ctx context.Context, db *gorm.DB, courseIDs []uint,
) (map[uint]int64, error) {
	var rows []idCount
	err := gormtx.DBFromContext(ctx, db).
		Table("questions").
		Select("units.course_id AS id, COUNT(*) AS count").
		Joins(joinUnits).
		Where("units.course_id IN ?", courseIDs).
		Where("units.deleted_at IS NULL AND questions.deleted_at IS NULL").
		Group("units.course_id").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("コースごとの問題数の取得に失敗しました: %w", err)
	}

	return countMap(rows), nil
}

// CountQuestionsGroupedByUnitID は、単元ごとの論理削除されていない問題の件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - map[uint]int64: 単元ごとの件数。問題が無い単元は含まない
//   - error: 失敗の内容
func CountQuestionsGroupedByUnitID(
	ctx context.Context, db *gorm.DB, unitIDs []uint,
) (map[uint]int64, error) {
	var rows []idCount
	err := gormtx.DBFromContext(ctx, db).
		Table("questions").
		Select("unit_id AS id, COUNT(*) AS count").
		Where("unit_id IN ? AND deleted_at IS NULL", unitIDs).
		Group("unit_id").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("単元ごとの問題数の取得に失敗しました: %w", err)
	}

	return countMap(rows), nil
}
