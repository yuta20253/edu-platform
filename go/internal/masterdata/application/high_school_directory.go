package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
)

// FindHighSchools は、識別子の集合に一致する高校の属性を返します。
//
// 概要:
// 該当しない識別子はエラーにせず、結果に含めません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - ids: 高校の識別子の集合
//
// 戻り値:
//   - []HighSchoolRef: 高校の属性。ids が空の場合は空スライス
//   - error: 失敗の内容
func (s *Service) FindHighSchools(ctx context.Context, ids []uint) ([]HighSchoolRef, error) {
	// 空の集合での IN を発行しない
	if len(ids) == 0 {
		return []HighSchoolRef{}, nil
	}

	rows, err := infrastructure.FindHighSchoolsByIDs(ctx, s.db, ids)
	if err != nil {
		return nil, err
	}

	refs := make([]HighSchoolRef, 0, len(rows))
	for _, r := range rows {
		refs = append(refs, HighSchoolRef{
			ID:           r.ID,
			Name:         r.Name,
			PrefectureID: r.PrefectureID,
			SchoolCode:   r.SchoolCode,
			CSVManaged:   r.CSVManaged,
		})
	}

	return refs, nil
}
