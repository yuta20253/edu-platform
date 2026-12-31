package gormrepo

import (
	"context"
	"fmt"
	"time"
)

// FindUnitIDsAnsweredInPeriod は、期間内に解答がある単元の識別子を重複なく返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - from: 期間の開始日
//   - to: 期間の終了日
//
// 戻り値:
//   - []uint: 単元の識別子の一覧
//   - error: 失敗の内容
func (r *adminAnswerStatsRepository) FindUnitIDsAnsweredInPeriod(
	ctx context.Context, from, to time.Time,
) ([]uint, error) {
	ids := []uint{}
	err := r.inPeriod(ctx, from, to).
		Distinct().Pluck("question_histories.unit_id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("解答がある単元の取得に失敗しました: %w", err)
	}

	return ids, nil
}

// FindUserIDsAnsweredSince は、解答日時が since 以降の解答がある利用者を重複なく返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - since: この日時以降の解答を対象にします
//
// 戻り値:
//   - []uint: 利用者の識別子の一覧
//   - error: 失敗の内容
func (r *adminAnswerStatsRepository) FindUserIDsAnsweredSince(
	ctx context.Context, since time.Time,
) ([]uint, error) {
	ids := []uint{}
	err := r.histories(ctx).Where("question_histories.answered_at >= ?", since).
		Distinct().Pluck("question_histories.user_id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("解答がある利用者の取得に失敗しました: %w", err)
	}

	return ids, nil
}
