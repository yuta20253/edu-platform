package gormrepo

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// japanDateColumn は、UTC で保存した解答日時の、日本時間の暦日です。
const japanDateColumn = "DATE(DATE_ADD(question_histories.answered_at, INTERVAL 9 HOUR))"

type adminAnswerStatsRepository struct {
	db *gorm.DB
}

// NewAdminAnswerStatsRepository は AdminAnswerStatsRepository を返します。
func NewAdminAnswerStatsRepository(db *gorm.DB) repository.AdminAnswerStatsRepository {
	return &adminAnswerStatsRepository{db: db}
}

// AggregateByUnit は、指定の利用者の解答数・正答数を単元ごとに返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: 利用者の識別子の一覧
//   - unitIDs: 単元の識別子の一覧。nil なら絞り込みません
//   - from: 期間の開始日
//   - to: 期間の終了日
//
// 戻り値:
//   - []repository.UnitAdminAnswerStats: 単元ごとの解答数・正答数
//   - error: 失敗の内容
func (r *adminAnswerStatsRepository) AggregateByUnit(
	ctx context.Context, userIDs []uint, unitIDs []uint, from, to time.Time,
) ([]repository.UnitAdminAnswerStats, error) {
	stats := []repository.UnitAdminAnswerStats{}
	err := scanStats(r.filtered(ctx, userIDs, unitIDs, from, to).
		Select("question_histories.unit_id, "+countColumns).
		Group("question_histories.unit_id"), &stats)

	return stats, err
}

// AggregateByQuestion は、指定の利用者の解答数・正答数を設問ごとに返します。
//
// 概要:
// 論理削除した問題への解答は除きます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: 利用者の識別子の一覧
//   - unitIDs: 単元の識別子の一覧。nil なら絞り込みません
//   - from: 期間の開始日
//   - to: 期間の終了日
//
// 戻り値:
//   - []repository.QuestionAdminAnswerStats: 設問ごとの解答数・正答数
//   - error: 失敗の内容
func (r *adminAnswerStatsRepository) AggregateByQuestion(
	ctx context.Context, userIDs []uint, unitIDs []uint, from, to time.Time,
) ([]repository.QuestionAdminAnswerStats, error) {
	stats := []repository.QuestionAdminAnswerStats{}
	err := scanStats(r.filtered(ctx, userIDs, unitIDs, from, to).
		Joins(joinActiveQuestions).
		Select("question_histories.question_id, questions.unit_id, "+countColumns).
		Group("question_histories.question_id, questions.unit_id"), &stats)

	return stats, err
}

// AggregateByUser は、指定の利用者の解答数・正答数を利用者ごとに返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: 利用者の識別子の一覧
//   - unitIDs: 単元の識別子の一覧。nil なら絞り込みません
//   - from: 期間の開始日
//   - to: 期間の終了日
//
// 戻り値:
//   - []repository.UserAdminAnswerStats: 利用者ごとの解答数・正答数
//   - error: 失敗の内容
func (r *adminAnswerStatsRepository) AggregateByUser(
	ctx context.Context, userIDs []uint, unitIDs []uint, from, to time.Time,
) ([]repository.UserAdminAnswerStats, error) {
	stats := []repository.UserAdminAnswerStats{}
	err := scanStats(r.filtered(ctx, userIDs, unitIDs, from, to).
		Select("question_histories.user_id, "+countColumns).
		Group("question_histories.user_id"), &stats)

	return stats, err
}

// AggregateByDate は、指定の利用者の解答数・正答数を日本時間の暦日ごとに返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: 利用者の識別子の一覧
//   - unitIDs: 単元の識別子の一覧。nil なら絞り込みません
//   - from: 期間の開始日
//   - to: 期間の終了日
//
// 戻り値:
//   - []repository.DateAdminAnswerStats: 日本時間の暦日ごとの解答数・正答数
//   - error: 失敗の内容
func (r *adminAnswerStatsRepository) AggregateByDate(
	ctx context.Context, userIDs []uint, unitIDs []uint, from, to time.Time,
) ([]repository.DateAdminAnswerStats, error) {
	stats := []repository.DateAdminAnswerStats{}
	err := scanStats(r.filtered(ctx, userIDs, unitIDs, from, to).
		Select(japanDateColumn+" AS date, "+
			"COUNT(DISTINCT question_histories.user_id) AS active_user_count, "+countColumns).
		Group(japanDateColumn), &stats)
	// DB の接続のロケーションによらず、暦日を UTC の0時で表す
	for i := range stats {
		y, m, d := stats[i].Date.Date()
		stats[i].Date = time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	}

	return stats, err
}

// histories は、論理削除していない解答履歴への問い合わせを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//
// 戻り値:
//   - *gorm.DB: 組み立てた問い合わせ
func (r *adminAnswerStatsRepository) histories(ctx context.Context) *gorm.DB {
	return gormtx.DBFromContext(ctx, r.db).Model(&questionHistoryModel{}).
		Where("question_histories.deleted_at IS NULL")
}

// inPeriod は、期間内の解答に絞る問い合わせを返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - from: 期間の開始日
//   - to: 期間の終了日
//
// 戻り値:
//   - *gorm.DB: 組み立てた問い合わせ
func (r *adminAnswerStatsRepository) inPeriod(ctx context.Context, from, to time.Time) *gorm.DB {
	start, end := japanDayRange(from, to)

	return r.histories(ctx).Where(
		"question_histories.answered_at >= ? AND question_histories.answered_at < ?", start, end)
}

// filtered は、inPeriod を利用者と単元で絞り込みます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: 利用者の識別子の一覧
//   - unitIDs: 単元の識別子の一覧。nil なら単元で絞り込みません
//   - from: 期間の開始日
//   - to: 期間の終了日
//
// 戻り値:
//   - *gorm.DB: 組み立てた問い合わせ
func (r *adminAnswerStatsRepository) filtered(
	ctx context.Context, userIDs, unitIDs []uint, from, to time.Time,
) *gorm.DB {
	query := r.inPeriod(ctx, from, to).Where("question_histories.user_id IN ?", userIDs)
	if unitIDs != nil {
		query = query.Where("question_histories.unit_id IN ?", unitIDs)
	}

	return query
}
