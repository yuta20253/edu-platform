// Package contextadapter は、他Contextが公開する参照操作を呼び出して、
// authentication Context の application.HighSchoolDirectory・GradeDirectory を実装します。
package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/authentication/application"
	"github.com/yuta20253/edu-platform/go/internal/masterdata"
)

// highSchoolFinder は、アダプタが使う master-data の操作です。本番では *masterdata.Context を渡します。
type highSchoolFinder interface {
	FindHighSchools(ctx context.Context, ids []uint) ([]masterdata.HighSchoolRef, error)
}

type highSchoolDirectory struct {
	finder highSchoolFinder
}

// NewHighSchoolDirectory は、master-data を参照する HighSchoolDirectory を返します。
func NewHighSchoolDirectory(finder highSchoolFinder) application.HighSchoolDirectory {
	return &highSchoolDirectory{finder: finder}
}

// ExistsHighSchool は、指定した高校が存在するかを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 高校の識別子
//
// 戻り値:
//   - bool: 存在すれば真
//   - error: 失敗の内容
func (d *highSchoolDirectory) ExistsHighSchool(ctx context.Context, id uint) (bool, error) {
	refs, err := d.finder.FindHighSchools(ctx, []uint{id})
	if err != nil {
		return false, fmt.Errorf("高校の取得に失敗しました: %w", err)
	}

	return len(refs) > 0, nil
}

// FindHighSchoolByID は、指定した高校を返します。
//
// 概要:
// 学校コードが無い高校の SchoolCode は空文字です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - id: 高校の識別子
//
// 戻り値:
//   - application.HighSchoolSummary: 高校
//   - bool: 存在しない場合は偽
//   - error: 失敗の内容
func (d *highSchoolDirectory) FindHighSchoolByID(
	ctx context.Context,
	id uint,
) (application.HighSchoolSummary, bool, error) {
	refs, err := d.finder.FindHighSchools(ctx, []uint{id})
	if err != nil {
		return application.HighSchoolSummary{}, false, fmt.Errorf("高校の取得に失敗しました: %w", err)
	}

	if len(refs) == 0 {
		return application.HighSchoolSummary{}, false, nil
	}

	ref := refs[0]
	summary := application.HighSchoolSummary{ID: ref.ID, Name: ref.Name, CSVManaged: ref.CSVManaged}

	if ref.SchoolCode != nil {
		summary.SchoolCode = *ref.SchoolCode
	}

	return summary, true, nil
}
