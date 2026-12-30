package questionanswering

import (
	"context"
	"time"
)

// 学習の分析向けの公開操作です。どれも論理削除した解答履歴と問題への解答を含みます。
// 利用者の確認は呼び出し側が行います。

// CountAnswers は、利用者の全期間の解答数・正答数を返します。
func (c *Context) CountAnswers(ctx context.Context, userID uint) (AnswerCountStats, error) {
	return c.stats.CountAnswers(ctx, userID)
}

// CountAnswersForUsers は、複数の利用者の解答数・正答数の合計を返します。
func (c *Context) CountAnswersForUsers(
	ctx context.Context, userIDs []uint,
) (AnswerCountStats, error) {
	return c.stats.CountAnswersForUsers(ctx, userIDs)
}

// AggregateAnswersByUnit は、利用者の解答数・正答数をコースと単元の組ごとに返します。
func (c *Context) AggregateAnswersByUnit(
	ctx context.Context, userID uint,
) ([]UnitAnswerStats, error) {
	return c.stats.AggregateAnswersByUnit(ctx, userID)
}

// AggregateAnswersByCourse は、利用者の指定期間の解答数・正答数をコースごとに返します。
// from から to は日本時間の暦日で、両端の日を含みます。
func (c *Context) AggregateAnswersByCourse(
	ctx context.Context, userID uint, from, to time.Time,
) ([]CourseAnswerStats, error) {
	return c.stats.AggregateAnswersByCourse(ctx, userID, from, to)
}

// AggregateAnswersByUserForCourse は、コースの解答数・正答数を利用者ごとに返します。
func (c *Context) AggregateAnswersByUserForCourse(
	ctx context.Context, courseID uint,
) ([]UserAnswerStats, error) {
	return c.stats.AggregateAnswersByUserForCourse(ctx, courseID)
}

// AggregateAnswersByUserForUnit は、単元の解答数・正答数を利用者ごとに返します。
func (c *Context) AggregateAnswersByUserForUnit(
	ctx context.Context, unitID uint,
) ([]UserAnswerStats, error) {
	return c.stats.AggregateAnswersByUserForUnit(ctx, unitID)
}
