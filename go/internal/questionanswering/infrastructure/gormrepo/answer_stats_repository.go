package gormrepo

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/yuta20253/edu-platform/go/internal/questionanswering/domain/repository"
	"github.com/yuta20253/edu-platform/go/internal/shared/transaction/gormtx"
)

// countColumns は、解答数と正答数を数える列です。
const countColumns = "COUNT(*) AS total, COALESCE(SUM(question_histories.is_correct), 0) AS correct"

// japanStandardTime は、暦日の基準のタイムゾーンです。
var japanStandardTime = time.FixedZone("Asia/Tokyo", 9*60*60)

type answerStatsRepository struct {
	db *gorm.DB
}

// NewAnswerStatsRepository は AnswerStatsRepository を返します。
func NewAnswerStatsRepository(db *gorm.DB) repository.AnswerStatsRepository {
	return &answerStatsRepository{db: db}
}

// CountAnswers は、利用者の全期間の解答数・正答数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - repository.AnswerCountStats: 解答数・正答数
//   - error: 失敗の内容
func (r *answerStatsRepository) CountAnswers(
	ctx context.Context, userID uint,
) (repository.AnswerCountStats, error) {
	var stats repository.AnswerCountStats
	err := scanStats(r.histories(ctx).Select(countColumns).Where("user_id = ?", userID), &stats)

	return stats, err
}

// CountAnswersForUsers は、複数の利用者の解答数・正答数の合計を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: 利用者の識別子の一覧
//
// 戻り値:
//   - repository.AnswerCountStats: 解答数・正答数の合計
//   - error: 失敗の内容
func (r *answerStatsRepository) CountAnswersForUsers(
	ctx context.Context, userIDs []uint,
) (repository.AnswerCountStats, error) {
	var stats repository.AnswerCountStats
	if len(userIDs) == 0 {
		return stats, nil
	}
	err := scanStats(r.histories(ctx).Select(countColumns).Where("user_id IN ?", userIDs), &stats)

	return stats, err
}

// AggregateAnswersByUnit は、利用者の解答数・正答数をコースと単元の組ごとに返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - []repository.UnitAnswerStats: コースと単元の組ごとの解答数・正答数
//   - error: 失敗の内容
func (r *answerStatsRepository) AggregateAnswersByUnit(
	ctx context.Context, userID uint,
) ([]repository.UnitAnswerStats, error) {
	stats := []repository.UnitAnswerStats{}
	err := scanStats(r.histories(ctx).
		Select("course_id, unit_id, "+countColumns+", MIN(created_at) AS first_answered_at").
		Where("user_id = ?", userID).Group("course_id, unit_id"), &stats)

	return stats, err
}

// AggregateAnswersByCourse は、利用者の指定期間の解答数・正答数をコースごとに返します。
//
// 概要:
// from から to は日本時間の暦日で、両端の日を含みます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - from: 期間の開始日
//   - to: 期間の終了日
//
// 戻り値:
//   - []repository.CourseAnswerStats: コースごとの解答数・正答数
//   - error: 失敗の内容
func (r *answerStatsRepository) AggregateAnswersByCourse(
	ctx context.Context, userID uint, from, to time.Time,
) ([]repository.CourseAnswerStats, error) {
	start, end := japanDayRange(from, to)
	stats := []repository.CourseAnswerStats{}
	err := scanStats(r.histories(ctx).Select("course_id, "+countColumns).
		Where("user_id = ? AND answered_at >= ? AND answered_at < ?", userID, start, end).
		Group("course_id"), &stats)

	return stats, err
}

// AggregateAnswersByUserForCourse は、コースの解答数・正答数を利用者ごとに返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - courseID: コースの識別子
//
// 戻り値:
//   - []repository.UserAnswerStats: 利用者ごとの解答数・正答数
//   - error: 失敗の内容
func (r *answerStatsRepository) AggregateAnswersByUserForCourse(
	ctx context.Context, courseID uint,
) ([]repository.UserAnswerStats, error) {
	return r.aggregateByUser(ctx, "course_id = ?", courseID)
}

// AggregateAnswersByUserForUnit は、単元の解答数・正答数を利用者ごとに返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - unitID: 単元の識別子
//
// 戻り値:
//   - []repository.UserAnswerStats: 利用者ごとの解答数・正答数
//   - error: 失敗の内容
func (r *answerStatsRepository) AggregateAnswersByUserForUnit(
	ctx context.Context, unitID uint,
) ([]repository.UserAnswerStats, error) {
	return r.aggregateByUser(ctx, "unit_id = ?", unitID)
}

func (r *answerStatsRepository) histories(ctx context.Context) *gorm.DB {
	return gormtx.DBFromContext(ctx, r.db).Model(&questionHistoryModel{})
}

// scanStats は、query の結果を dest に読み込みます。
//
// 引数:
//   - query: 集計の問い合わせ
//   - dest: 読み込み先
//
// 戻り値:
//   - error: 失敗の内容
func scanStats(query *gorm.DB, dest any) error {
	if err := query.Scan(dest).Error; err != nil {
		return fmt.Errorf("解答の集計に失敗しました: %w", err)
	}

	return nil
}

// japanDayRange は、from の日の始まりから to の日の終わりの直後までを返します。
//
// 概要:
// from と to は、年月日が日本時間の暦日を表します。
//
// 引数:
//   - from: 期間の開始日
//   - to: 期間の終了日
//
// 戻り値:
//   - time.Time: 期間の始まり（UTC）
//   - time.Time: 期間の終わりの直後（UTC）
func japanDayRange(from, to time.Time) (start, end time.Time) {
	y, m, d := from.Date()
	start = time.Date(y, m, d, 0, 0, 0, 0, japanStandardTime).UTC()
	y, m, d = to.Date()
	end = time.Date(y, m, d+1, 0, 0, 0, 0, japanStandardTime).UTC()

	return start, end
}

func (r *answerStatsRepository) aggregateByUser(
	ctx context.Context, condition string, id uint,
) ([]repository.UserAnswerStats, error) {
	stats := []repository.UserAnswerStats{}
	err := scanStats(r.histories(ctx).Select("user_id, "+countColumns).
		Where(condition, id).Group("user_id"), &stats)

	return stats, err
}
