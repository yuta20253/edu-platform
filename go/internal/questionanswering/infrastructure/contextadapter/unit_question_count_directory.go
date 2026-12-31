package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum"
	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/valueobject"
)

// UnitQuestionCountDirectory は、curriculum の公開操作で問題数を参照します。
type UnitQuestionCountDirectory struct {
	curriculum *curriculum.Context
}

// NewUnitQuestionCountDirectory は UnitQuestionCountDirectory を返します。
func NewUnitQuestionCountDirectory(
	curriculumContext *curriculum.Context,
) *UnitQuestionCountDirectory {
	return &UnitQuestionCountDirectory{curriculum: curriculumContext}
}

// CountQuestions は、unitIDs の単元に属する問題の件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の一覧
//
// 戻り値:
//   - int: 問題の件数
//   - error: 失敗の内容
func (d *UnitQuestionCountDirectory) CountQuestions(
	ctx context.Context, unitIDs valueobject.UnitIDSet,
) (int, error) {
	count, err := d.curriculum.CountQuestions(ctx, unitIDs.Slice())
	if err != nil {
		return 0, fmt.Errorf("問題数の参照に失敗しました: %w", err)
	}

	return count, nil
}
