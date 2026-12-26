package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
)

// PrefectureItem は、都道府県一覧の出力です。
type PrefectureItem struct {
	ID   uint
	Name string
}

// ListPrefectures は、都道府県を全件、id の昇順で返します。絞り込みを行いません。
// 未認証でも呼ばれるため、操作者を取りません。0件の場合は空スライスを返します。
func (s *Service) ListPrefectures(ctx context.Context) ([]PrefectureItem, error) {
	rows, err := infrastructure.FindAllPrefectures(ctx, s.db)
	if err != nil {
		return nil, err
	}

	items := make([]PrefectureItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, PrefectureItem{ID: r.ID, Name: r.Name})
	}

	return items, nil
}
