package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
)

// SearchAddressesQuery は、住所検索の入力です。
// PrefectureID は必須チェックを通過し、識別子として解釈した値です（解釈できない値は0）。
// City・Town は空文字・空白のみを未指定として扱います。
type SearchAddressesQuery struct {
	PrefectureID uint
	City         string
	Town         string
}

// AddressItem は、住所検索の出力です。
// Prefecture は、住所に都道府県が紐づいていない場合に nil です。
type AddressItem struct {
	ID         uint
	PostalCode string
	City       string
	Town       *string
	Prefecture *PrefectureItem
}

// SearchAddresses は、都道府県・市区町村・町域に一致する論理削除されていない住所を返します。
// 都道府県の指定はPresentation層で確認済みのため、ここでは検証しません。
// 空文字・空白のみの City・Town の扱いは検索側が判定します。0件の場合は空スライスを返します。
func (s *Service) SearchAddresses(
	ctx context.Context,
	q SearchAddressesQuery,
) ([]AddressItem, error) {
	rows, err := infrastructure.SearchAddresses(ctx, s.db, q.PrefectureID, q.City, q.Town)
	if err != nil {
		return nil, err
	}

	items := make([]AddressItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, toAddressItem(r))
	}

	return items, nil
}

// toAddressItem は、検索が返した1行を AddressItem へ変換します。
// StreetAddress は出力に含めません。PrefectureName が nil の行は Prefecture を nil にします。
func toAddressItem(r infrastructure.AddressWithPrefectureRow) AddressItem {
	item := AddressItem{
		ID:         r.ID,
		PostalCode: r.PostalCode,
		City:       r.City,
		Town:       r.Town,
	}
	if r.PrefectureID != nil && r.PrefectureName != nil {
		item.Prefecture = &PrefectureItem{ID: *r.PrefectureID, Name: *r.PrefectureName}
	}

	return item
}
