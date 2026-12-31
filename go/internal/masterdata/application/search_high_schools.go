package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
)

// searchHighSchoolsLimit は、高校検索が返す件数の上限です。件数は本機能の表示仕様です。
const searchHighSchoolsLimit = 20

// SearchHighSchoolsQuery は、高校検索の入力です。
// PrefectureID は未指定を nil で表します。
type SearchHighSchoolsQuery struct {
	PrefectureID *uint
	Keyword      string
}

// HighSchoolItem は、高校検索の出力です。SchoolCode・PrefectureID は含めません。
type HighSchoolItem struct {
	ID         uint
	Name       string
	CSVManaged bool
}

// SearchHighSchools は、都道府県で絞り込んだ高校を名前の昇順で最大20件返します。
//
// 概要:
// PrefectureID が nil の場合も弾かず、そのまま検索へ渡します（検索側で0件になる）。
// 空文字・空白のみの Keyword の扱いは検索側が判定します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - q: 都道府県とキーワード
//
// 戻り値:
//   - []HighSchoolItem: 高校の一覧。0件の場合は空スライス
//   - error: 失敗の内容
func (s *Service) SearchHighSchools(
	ctx context.Context,
	q SearchHighSchoolsQuery,
) ([]HighSchoolItem, error) {
	rows, err := infrastructure.SearchHighSchools(
		ctx, s.db, q.PrefectureID, q.Keyword, searchHighSchoolsLimit,
	)
	if err != nil {
		return nil, err
	}

	items := make([]HighSchoolItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, HighSchoolItem{ID: r.ID, Name: r.Name, CSVManaged: r.CSVManaged})
	}

	return items, nil
}
