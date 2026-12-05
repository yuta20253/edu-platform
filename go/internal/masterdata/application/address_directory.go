package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
)

// FindAddresses は、識別子の集合に一致する住所の属性を返します。
// 論理削除済みの住所も返します。該当しない識別子はエラーにせず、結果に含めません。
func (s *Service) FindAddresses(ctx context.Context, ids []uint) ([]AddressRef, error) {
	// 空の集合での IN を発行しない
	if len(ids) == 0 {
		return []AddressRef{}, nil
	}

	rows, err := infrastructure.FindAddressesByIDs(ctx, s.db, ids)
	if err != nil {
		return nil, err
	}

	refs := make([]AddressRef, 0, len(rows))
	for _, r := range rows {
		refs = append(refs, AddressRef{
			ID:             r.ID,
			PostalCode:     r.PostalCode,
			City:           r.City,
			Town:           r.Town,
			PrefectureID:   r.PrefectureID,
			PrefectureName: r.PrefectureName,
		})
	}

	return refs, nil
}

// SearchAddressCandidates は、都道府県・市区町村・町域で絞り込んだ論理削除されていない住所を、
// 都道府県の名称とともに返します。エンドポイントの住所検索と同じ検索を使います。
// 都道府県の指定の検証は呼び出し元が行います。0件の場合は空スライスを返します。
func (s *Service) SearchAddressCandidates(
	ctx context.Context,
	prefectureID uint,
	city, town string,
) ([]AddressCandidate, error) {
	rows, err := infrastructure.SearchAddresses(ctx, s.db, prefectureID, city, town)
	if err != nil {
		return nil, err
	}

	candidates := make([]AddressCandidate, 0, len(rows))
	for _, r := range rows {
		c := AddressCandidate{
			ID:         r.ID,
			PostalCode: r.PostalCode,
			City:       r.City,
			Town:       r.Town,
		}
		if r.PrefectureID != nil && r.PrefectureName != nil {
			c.Prefecture = &PrefectureRef{ID: *r.PrefectureID, Name: *r.PrefectureName}
		}
		candidates = append(candidates, c)
	}

	return candidates, nil
}
