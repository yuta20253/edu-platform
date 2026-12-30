package repository

import (
	"context"
	"time"
)

// AnswerCountStats は、解答数と正答数です。
type AnswerCountStats struct {
	Total   int64
	Correct int64
}

// UnitAnswerStats は、コースと単元の組ごとの解答数・正答数と、最初の解答日時です。
type UnitAnswerStats struct {
	CourseID        uint
	UnitID          uint
	Total           int64
	Correct         int64
	FirstAnsweredAt time.Time
}

// CourseAnswerStats は、コースごとの解答数・正答数です。
type CourseAnswerStats struct {
	CourseID uint
	Total    int64
	Correct  int64
}

// UserAnswerStats は、利用者ごとの解答数・正答数です。
type UserAnswerStats struct {
	UserID  uint
	Total   int64
	Correct int64
}

// AnswerStatsRepository は、学習の分析向けに解答履歴を集計します。
// どの操作も、論理削除した解答履歴と、論理削除した問題への解答を含みます。
type AnswerStatsRepository interface {
	// CountAnswers は、利用者の全期間の解答数・正答数を返します。
	CountAnswers(ctx context.Context, userID uint) (AnswerCountStats, error)
	// CountAnswersForUsers は、複数の利用者の解答数・正答数の合計を返します。
	CountAnswersForUsers(ctx context.Context, userIDs []uint) (AnswerCountStats, error)
	// AggregateAnswersByUnit は、利用者の解答数・正答数をコースと単元の組ごとに返します。
	AggregateAnswersByUnit(ctx context.Context, userID uint) ([]UnitAnswerStats, error)
	// AggregateAnswersByCourse は、利用者の解答数・正答数をコースごとに返します。
	// from から to は日本時間の暦日で、両端の日を含みます。
	AggregateAnswersByCourse(
		ctx context.Context, userID uint, from, to time.Time,
	) ([]CourseAnswerStats, error)
	// AggregateAnswersByUserForCourse は、コースの解答数・正答数を利用者ごとに返します。
	AggregateAnswersByUserForCourse(ctx context.Context, courseID uint) ([]UserAnswerStats, error)
	// AggregateAnswersByUserForUnit は、単元の解答数・正答数を利用者ごとに返します。
	AggregateAnswersByUserForUnit(ctx context.Context, unitID uint) ([]UserAnswerStats, error)
}
