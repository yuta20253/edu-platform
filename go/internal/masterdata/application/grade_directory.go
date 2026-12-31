package application

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/masterdata/infrastructure"
)

// FindGrades は、識別子の集合に一致する学年の属性を、表示名を付けて返します。
//
// 概要:
// 該当しない識別子はエラーにせず、結果に含めません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - ids: 学年の識別子の集合
//
// 戻り値:
//   - []GradeRef: 学年の属性。ids が空の場合は空スライス
//   - error: 失敗の内容
func (s *Service) FindGrades(ctx context.Context, ids []uint) ([]GradeRef, error) {
	// 空の集合での IN を発行しない
	if len(ids) == 0 {
		return []GradeRef{}, nil
	}

	rows, err := infrastructure.FindGradesByIDs(ctx, s.db, ids)
	if err != nil {
		return nil, err
	}

	return toGradeRefs(rows), nil
}

// FindGradesByHighSchoolID は、指定された高校に属する学年を年次の昇順で、表示名を付けて返します。
//
// 概要:
// 高校の実在確認を行いません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - highSchoolID: 高校の識別子
//
// 戻り値:
//   - []GradeRef: 学年の属性。該当がなければ空スライス
//   - error: 失敗の内容
func (s *Service) FindGradesByHighSchoolID(
	ctx context.Context,
	highSchoolID uint,
) ([]GradeRef, error) {
	rows, err := infrastructure.FindGradesByHighSchoolID(ctx, s.db, highSchoolID)
	if err != nil {
		return nil, err
	}

	return toGradeRefs(rows), nil
}

// FindGradeIDsByYear は、指定された年次を持つ学年の識別子を返します。
//
// 概要:
// 学校で絞り込みません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - year: 年次
//
// 戻り値:
//   - []uint: 学年の識別子
//   - error: 失敗の内容
func (s *Service) FindGradeIDsByYear(ctx context.Context, year int) ([]uint, error) {
	return infrastructure.FindGradeIDsByYear(ctx, s.db, year)
}

func toGradeRefs(rows []infrastructure.GradeRow) []GradeRef {
	refs := make([]GradeRef, 0, len(rows))
	for _, r := range rows {
		refs = append(refs, GradeRef{
			ID:           r.ID,
			HighSchoolID: r.HighSchoolID,
			Year:         r.Year,
			DisplayName:  displayNameOf(r.Year),
		})
	}

	return refs
}
