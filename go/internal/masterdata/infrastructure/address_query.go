package infrastructure

import (
	"context"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/likeescape"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// SearchAddresses は、都道府県で絞り込んだ論理削除されていない住所を、都道府県名とともに返します。
//
// 概要:
// city・town が空白のみでなければ、それぞれ部分一致で絞り込みます（前後の空白は除かずに使う）。
// 結果は addresses.id の昇順に並べます
// （Rails の AddressesQuery は並び替えを指定せず、主キーの順に返す）。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - prefectureID: 都道府県の識別子
//   - city: 市区町村の検索語
//   - town: 町域の検索語
//
// 戻り値:
//   - []AddressWithPrefectureRow: 住所の行
//   - error: 失敗の内容
func SearchAddresses(
	ctx context.Context,
	db *gorm.DB,
	prefectureID uint,
	city, town string,
) ([]AddressWithPrefectureRow, error) {
	query := gormtx.DBFromContext(ctx, db).
		Model(&addressModel{}).
		Select("addresses.id, addresses.postal_code, addresses.city, addresses.town, "+
			"addresses.prefecture_id, prefectures.name AS prefecture_name").
		// prefecture_id は NULL を許すため、内部結合で行が落ちないよう LEFT JOIN とする
		Joins("LEFT JOIN prefectures ON prefectures.id = addresses.prefecture_id").
		Where("addresses.prefecture_id = ?", prefectureID).
		Where("addresses.deleted_at IS NULL").
		Order("addresses.id")

	if strings.TrimSpace(city) != "" {
		query = query.Where("addresses.city LIKE ? "+likeescape.Clause, "%"+likeescape.Escape(city)+"%")
	}
	if strings.TrimSpace(town) != "" {
		query = query.Where("addresses.town LIKE ? "+likeescape.Clause, "%"+likeescape.Escape(town)+"%")
	}

	var rows []AddressWithPrefectureRow
	if err := query.Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("住所の検索に失敗しました: %w", err)
	}

	return rows, nil
}

// FindAddressesByIDs は、識別子の集合に一致する住所を、都道府県名とともに返します。
//
// 概要:
// 論理削除済みも返します。都道府県が無い住所も返し、
// その行では PrefectureID・PrefectureName が nil になります。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - db: DB接続。ctx にトランザクションがあればそちらを使う
//   - ids: 住所の識別子の集合
//
// 戻り値:
//   - []AddressWithPrefectureRow: 住所の行
//   - error: 失敗の内容
func FindAddressesByIDs(
	ctx context.Context,
	db *gorm.DB,
	ids []uint,
) ([]AddressWithPrefectureRow, error) {
	var rows []AddressWithPrefectureRow
	err := gormtx.DBFromContext(ctx, db).
		Model(&addressModel{}).
		Select("addresses.id, addresses.postal_code, addresses.city, addresses.town, "+
			"addresses.prefecture_id, prefectures.name AS prefecture_name").
		// prefecture_id は NULL を許すため、内部結合で行が落ちないよう LEFT JOIN とする
		Joins("LEFT JOIN prefectures ON prefectures.id = addresses.prefecture_id").
		Where("addresses.id IN ?", ids).
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("住所の取得に失敗しました: %w", err)
	}

	return rows, nil
}
