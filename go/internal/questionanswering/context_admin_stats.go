package questionanswering

import (
	"context"
	"time"
)

// 管理者向けの公開操作です。論理削除した解答履歴と問題への解答を除きます
// （FindUserIDsAnsweredSince は問題の論理削除を見ません）。認可は呼び出し側が行います。
// from から to は日本時間の暦日で、両端の日を含みます。unitIDs が nil なら単元で絞り込みません。

// AggregateAdminAnswersByUnit は、指定の利用者の解答数・正答数を単元ごとに返します。
func (c *Context) AggregateAdminAnswersByUnit(
	ctx context.Context, userIDs, unitIDs []uint, from, to time.Time,
) ([]UnitAdminAnswerStats, error) {
	return c.adminStats.AggregateByUnit(ctx, userIDs, unitIDs, from, to)
}

// AggregateAdminAnswersByQuestion は、指定の利用者の解答数・正答数を設問ごとに返します。
func (c *Context) AggregateAdminAnswersByQuestion(
	ctx context.Context, userIDs, unitIDs []uint, from, to time.Time,
) ([]QuestionAdminAnswerStats, error) {
	return c.adminStats.AggregateByQuestion(ctx, userIDs, unitIDs, from, to)
}

// AggregateAdminAnswersByUser は、指定の利用者の解答数・正答数を利用者ごとに返します。
func (c *Context) AggregateAdminAnswersByUser(
	ctx context.Context, userIDs, unitIDs []uint, from, to time.Time,
) ([]UserAdminAnswerStats, error) {
	return c.adminStats.AggregateByUser(ctx, userIDs, unitIDs, from, to)
}

// AggregateAdminAnswersByDate は、指定の利用者の解答数・正答数を暦日ごとに返します。
func (c *Context) AggregateAdminAnswersByDate(
	ctx context.Context, userIDs, unitIDs []uint, from, to time.Time,
) ([]DateAdminAnswerStats, error) {
	return c.adminStats.AggregateByDate(ctx, userIDs, unitIDs, from, to)
}

// FindUnitIDsAnsweredInPeriod は、期間内に解答がある単元の識別子を重複なく返します。
func (c *Context) FindUnitIDsAnsweredInPeriod(
	ctx context.Context, from, to time.Time,
) ([]uint, error) {
	return c.adminStats.FindUnitIDsAnsweredInPeriod(ctx, from, to)
}

// FindUserIDsAnsweredSince は、解答日時が since 以降の解答がある利用者を重複なく返します。
func (c *Context) FindUserIDsAnsweredSince(
	ctx context.Context, since time.Time,
) ([]uint, error) {
	return c.adminStats.FindUserIDsAnsweredSince(ctx, since)
}
