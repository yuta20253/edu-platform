// Package contextadapter は、goal-management の他Contextへの依存を、相手の公開操作で満たします。
package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
)

type unitDirectory struct {
	curriculumContext *curriculum.Context
}

// NewUnitDirectory は、curriculum の公開操作を使う UnitDirectory を返します。
func NewUnitDirectory(curriculumContext *curriculum.Context) application.UnitDirectory {
	return unitDirectory{curriculumContext: curriculumContext}
}

// FindUnitsByIDs は、unitIDs の単元の情報を返します。
//
// 概要:
// unitIDs が空の場合は問い合わせません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - []application.UnitRef: 単元の情報
//   - error: 失敗の内容
func (d unitDirectory) FindUnitsByIDs(
	ctx context.Context, unitIDs []uint,
) ([]application.UnitRef, error) {
	if len(unitIDs) == 0 {
		return []application.UnitRef{}, nil
	}

	units, err := d.curriculumContext.FindUnitsByIDs(ctx, unitIDs)
	if err != nil {
		return nil, fmt.Errorf("単元の情報の取得に失敗しました: %w", err)
	}

	refs := make([]application.UnitRef, 0, len(units))
	for _, u := range units {
		refs = append(refs, application.UnitRef{
			ID: u.ID, CourseID: u.CourseID, UnitName: u.UnitName,
			CourseLevelNumber: u.CourseLevelNumber, CourseLevelName: u.CourseLevelName,
		})
	}

	return refs, nil
}
