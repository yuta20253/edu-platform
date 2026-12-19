package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
)

// GradeItem は、学年一覧の出力です。HighSchoolID は含めません。
// DisplayName は年次から導出した表示名です。
type GradeItem struct {
	ID          uint
	Year        int
	DisplayName string
}

// ListGradesByHighSchool は、指定された高校に属する学年を年次の昇順で、表示名を付けて返します。
// 高校の実在確認を行わず、存在しない識別子（0を含む）では空スライスを返します。
func (s *Service) ListGradesByHighSchool(
	ctx context.Context,
	highSchoolID uint,
) ([]GradeItem, error) {
	rows, err := infrastructure.FindGradesByHighSchoolID(ctx, s.db, highSchoolID)
	if err != nil {
		return nil, err
	}

	items := make([]GradeItem, 0, len(rows))
	for _, r := range rows {
		items = append(items, GradeItem{ID: r.ID, Year: r.Year, DisplayName: displayNameOf(r.Year)})
	}

	return items, nil
}
