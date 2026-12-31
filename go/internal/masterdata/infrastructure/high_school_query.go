package infrastructure

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/likeescape"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// SearchHighSchools は、都道府県で絞り込んだ高校を name の昇順で limit 件まで返します。
//
// 概要:
// prefectureID が nil の場合も prefecture_id IS NULL として条件を適用します
// （high_schools.prefecture_id は NOT NULL のため0件になる）。
// keyword が空白のみでなければ name の部分一致で絞り込みます（前後の空白は除かずに使う）。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - prefectureID: 都道府県の識別子
//   - keyword: 名前の検索語
//   - limit: 返す件数の上限
//
// 戻り値:
//   - []HighSchoolRow: 高校の行
//   - error: 失敗の内容
func SearchHighSchools(
	ctx context.Context,
	db *gorm.DB,
	prefectureID *uint,
	keyword string,
	limit int,
) ([]HighSchoolRow, error) {
	query := gormtx.DBFromContext(ctx, db).Model(&highSchoolModel{})

	if prefectureID == nil {
		query = query.Where("prefecture_id IS NULL")
	} else {
		query = query.Where("prefecture_id = ?", *prefectureID)
	}
	if strings.TrimSpace(keyword) != "" {
		query = query.Where("name LIKE ? "+likeescape.Clause, "%"+likeescape.Escape(keyword)+"%")
	}

	var rows []HighSchoolRow
	if err := query.Order("name ASC").Limit(limit).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("高校の検索に失敗しました: %w", err)
	}

	return rows, nil
}

// FindHighSchoolsByIDs は、識別子の集合に一致する高校を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - ids: 高校の識別子の集合
//
// 戻り値:
//   - []HighSchoolRow: 高校の行
//   - error: 失敗の内容
func FindHighSchoolsByIDs(ctx context.Context, db *gorm.DB, ids []uint) ([]HighSchoolRow, error) {
	var rows []HighSchoolRow
	err := gormtx.DBFromContext(ctx, db).
		Model(&highSchoolModel{}).
		Where("id IN ?", ids).
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("高校の取得に失敗しました: %w", err)
	}

	return rows, nil
}
