package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
)

// FindAddresses は、識別子の集合に一致する住所の属性を返します。
//
// 概要:
// 論理削除済みの住所も返します。該当しない識別子はエラーにせず、結果に含めません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - ids: 住所の識別子の集合
//
// 戻り値:
//   - []AddressRef: 住所の属性。ids が空の場合は空スライス
//   - error: 失敗の内容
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

// SearchAddressCandidates は、都道府県・市区町村・町域で絞り込んだ、論理削除されていない住所を返します。
//
// 概要:
// 都道府県の名称とともに返します。エンドポイントの住所検索と同じ検索を使います。
// 都道府県の指定の検証は呼び出し元が行います。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - prefectureID: 都道府県の識別子
//   - city: 市区町村の検索語
//   - town: 町域の検索語
//
// 戻り値:
//   - []AddressCandidate: 住所の候補。0件の場合は空スライス
//   - error: 失敗の内容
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
