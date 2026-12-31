package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/drafttask/application"
)

// UnitDirectory は、curriculum の公開操作で単元を参照します。
type UnitDirectory struct {
	curriculumContext *curriculum.Context
}

// NewUnitDirectory は UnitDirectory を返します。
func NewUnitDirectory(curriculumContext *curriculum.Context) *UnitDirectory {
	return &UnitDirectory{curriculumContext: curriculumContext}
}

// ExistsAll は、unitIDs の単元がすべて存在するかを返します。
//
// 概要:
// 論理削除済みの単元も存在するとみなします。重複がある場合は偽です。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の並び
//
// 戻り値:
//   - bool: すべて存在するなら真
//   - error: 失敗の内容
func (d *UnitDirectory) ExistsAll(
	ctx context.Context, unitIDs application.UnitIDSet,
) (bool, error) {
	exists, err := d.curriculumContext.ExistsAllUnits(ctx, unitIDs)
	if err != nil {
		return false, fmt.Errorf("単元の存在の確認に失敗しました: %w", err)
	}

	return exists, nil
}

// FindUnitsByIDs は、unitIDs の単元の情報を返します。
//
// 概要:
// unitIDs が空の場合は問い合わせません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の並び
//
// 戻り値:
//   - []application.UnitRef: 単元の情報
//   - error: 失敗の内容
func (d *UnitDirectory) FindUnitsByIDs(
	ctx context.Context, unitIDs application.UnitIDSet,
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
