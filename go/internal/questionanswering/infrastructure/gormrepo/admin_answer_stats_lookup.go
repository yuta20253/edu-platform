package gormrepo

import (
	"context"
	"fmt"
	"time"
)

// FindUnitIDsAnsweredInPeriod は、期間内に解答がある単元の識別子を重複なく返します。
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
