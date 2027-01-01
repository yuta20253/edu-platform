package application

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// studyDate は、開始時刻（UTC）を日本時間の暦日にする式です。
const studyDate = "DATE(DATE_ADD(started_at, INTERVAL 9 HOUR))"

// StudyLogStatsStore は、学習ログの集計を担います。
//
// StudyLogStore と違い、論理削除済みの学習ログを除きます。
type StudyLogStatsStore struct {
	db *gorm.DB
}

// NewStudyLogStatsStore は StudyLogStatsStore を返します。
func NewStudyLogStatsStore(db *gorm.DB) *StudyLogStatsStore {
	return &StudyLogStatsStore{db: db}
}

// FindStudiedDates は、利用者が学習した日本時間の暦日を重複なく返します。
//
// 概要:
// 暦日は時刻が0時の time.UTC の値です。並び順は決めていません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - []time.Time: 暦日の一覧
//   - error: 失敗の内容
func (s *StudyLogStatsStore) FindStudiedDates(
	ctx context.Context, userID uint,
) ([]time.Time, error) {
	var rows []struct{ Date time.Time }
	err := s.alive(ctx).Select("DISTINCT "+studyDate+" AS date").
		Where("user_id = ?", userID).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("学習した日の取得に失敗しました: %w", err)
	}

	dates := make([]time.Time, 0, len(rows))
	for _, row := range rows {
		dates = append(dates, asCalendarDay(row.Date))
	}

	return dates, nil
}

// SumStudyMinutesByDate は、利用者の学習時間を日本時間の暦日ごとに合計します。
//
// 概要:
// 期間は from の日から to の日まで（両端を含む）です。学習ログのない日は含めません。
// 所要時間が未記録のログは0分とします。並び順は決めていません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - []DailyStudyMinutes: 暦日ごとの合計
//   - error: 失敗の内容
func (s *StudyLogStatsStore) SumStudyMinutesByDate(
	ctx context.Context, userID uint, from, to time.Time,
) ([]DailyStudyMinutes, error) {
	var sums []DailyStudyMinutes
	err := s.alive(ctx).Scopes(studiedBetween(from, to)).
		Select(studyDate+" AS date, COALESCE(SUM(duration_minutes), 0) AS minutes").
		Where("user_id = ?", userID).Group(studyDate).Scan(&sums).Error
	if err != nil {
		return nil, fmt.Errorf("日ごとの学習時間の集計に失敗しました: %w", err)
	}

	for i := range sums {
		sums[i].Date = asCalendarDay(sums[i].Date)
	}

	return sums, nil
}

// FindActiveUserIDsAndSumStudyMinutesInPeriod は、期間内に学習した利用者と、学習時間の合計を返します。
//
// 概要:
// userIDs の利用者だけを対象にします。期間は from の日から to の日まで（両端を含む）です。
// 所要時間が未記録のログは0分とします。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: 対象の利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - []uint: 学習記録のある利用者の識別子
//   - int: 学習時間の合計（分）
//   - error: 失敗の内容
func (s *StudyLogStatsStore) FindActiveUserIDsAndSumStudyMinutesInPeriod(
	ctx context.Context, userIDs []uint, from, to time.Time,
) ([]uint, int, error) {
	target := func(db *gorm.DB) *gorm.DB {
		return db.Scopes(studiedBetween(from, to)).Where("user_id IN ?", userIDs)
	}

	var activeIDs []uint
	if err := s.alive(ctx).Scopes(target).Distinct().Pluck("user_id", &activeIDs).Error; err != nil {
		return nil, 0, fmt.Errorf("学習した利用者の取得に失敗しました: %w", err)
	}

	var total int
	err := s.alive(ctx).Scopes(target).
		Select("COALESCE(SUM(duration_minutes), 0)").Scan(&total).Error
	if err != nil {
		return nil, 0, fmt.Errorf("学習時間の集計に失敗しました: %w", err)
	}

	return activeIDs, total, nil
}

// FindActiveUserIDsSince は、since 以降に学習を開始した利用者を重複なく返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - since: 起点の時刻。ちょうどの時刻を含む
//
// 戻り値:
//   - []uint: 利用者の識別子
//   - error: 失敗の内容
func (s *StudyLogStatsStore) FindActiveUserIDsSince(
	ctx context.Context, since time.Time,
) ([]uint, error) {
	var userIDs []uint
	err := s.alive(ctx).Where("started_at >= ?", since).
		Distinct().Pluck("user_id", &userIDs).Error
	if err != nil {
		return nil, fmt.Errorf("学習した利用者の取得に失敗しました: %w", err)
	}

	return userIDs, nil
}

// alive は、論理削除されていない学習ログへの問い合わせを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//
// 戻り値:
//   - *gorm.DB: 問い合わせ
func (s *StudyLogStatsStore) alive(ctx context.Context) *gorm.DB {
	return gormtx.DBFromContext(ctx, s.db).Model(&StudyLog{}).Where("deleted_at IS NULL")
}

// studiedBetween は、暦日が from から to までの条件を返します。
//
// 引数:
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - func(*gorm.DB) *gorm.DB: 条件を加える関数
func studiedBetween(from, to time.Time) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		// 境界の日がずれないように、日付の文字列で比較する
		return db.Where(studyDate+" BETWEEN ? AND ?",
			from.Format(time.DateOnly), to.Format(time.DateOnly))
	}
}

// asCalendarDay は、DB から読んだ日付を、時刻が0時の time.UTC の値にします。
//
// 引数:
//   - date: DB から読んだ日付
//
// 戻り値:
//   - time.Time: 暦日
func asCalendarDay(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}
