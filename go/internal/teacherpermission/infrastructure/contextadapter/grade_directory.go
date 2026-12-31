package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/masterdata"
	"github.com/yuta20253/edu-platform/go/internal/teacherpermission/application"
)

// gradeFinder は、アダプタが使う master-data の操作です。本番では *masterdata.Context を渡します。
type gradeFinder interface {
	FindGrades(ctx context.Context, ids []uint) ([]masterdata.GradeRef, error)
}

type gradeDirectory struct {
	finder gradeFinder
}

// NewGradeDirectory は、master-data を参照する GradeDirectory を返します。
func NewGradeDirectory(finder gradeFinder) application.GradeDirectory {
	return &gradeDirectory{finder: finder}
}

// FindGradeByID は、指定した学年を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 学年の識別子
//
// 戻り値:
//   - application.GradeSummary: 学年
//   - bool: 存在しない場合は偽
//   - error: 失敗の内容
func (d *gradeDirectory) FindGradeByID(
	ctx context.Context,
	id uint,
) (application.GradeSummary, bool, error) {
	grades, err := d.finder.FindGrades(ctx, []uint{id})
	if err != nil {
		return application.GradeSummary{}, false, fmt.Errorf("学年の取得に失敗しました: %w", err)
	}

	if len(grades) == 0 {
		return application.GradeSummary{}, false, nil
	}

	grade := grades[0]

	return application.GradeSummary{
		ID: grade.ID, Year: grade.Year, DisplayName: grade.DisplayName,
	}, true, nil
}
