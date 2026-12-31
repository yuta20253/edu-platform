package application

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/curriculum/infrastructure"
)

// CountQuestions は、unitIDs の単元に属する、論理削除されていない問題の件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitIDs: 単元の識別子の集合
//
// 戻り値:
//   - int: 問題の件数
//   - error: 失敗の内容
func (s *Service) CountQuestions(ctx context.Context, unitIDs []uint) (int, error) {
	n, err := infrastructure.CountQuestionsByUnitIDs(ctx, s.db, unitIDs)
	if err != nil {
		return 0, fmt.Errorf("問題数の集計に失敗しました: %w", err)
	}

	return int(n), nil
}

// CountAllQuestions は、論理削除されていない問題の総数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//
// 戻り値:
//   - int: 問題の総数
//   - error: 失敗の内容
func (s *Service) CountAllQuestions(ctx context.Context) (int, error) {
	n, err := infrastructure.CountActiveQuestions(ctx, s.db)
	if err != nil {
		return 0, fmt.Errorf("問題の総数の集計に失敗しました: %w", err)
	}

	return int(n), nil
}
