package application

import (
	"context"
	"fmt"
	"log/slog"
)

// earliestGoalLimit は、ダッシュボードに表示する目標の件数の上限です。
const earliestGoalLimit = 5

// DashboardData は、ダッシュボードに表示する情報です。
type DashboardData struct {
	Goals            []GoalSummary
	TodayAnswerCount int
}

// Service は、ダッシュボードの手続きを持ちます。
type Service struct {
	goals   GoalSummaryDirectory
	answers TodayAnswerCountDirectory
	logger  *slog.Logger
}

// NewService は Service を返します。
func NewService(
	goals GoalSummaryDirectory,
	answers TodayAnswerCountDirectory,
	logger *slog.Logger,
) *Service {
	return &Service{goals: goals, answers: answers, logger: logger}
}

// GetDashboard は、期限の早い順の目標と当日の解答件数を返します。
//
// 概要:
// 当日の解答件数の取得に失敗した場合は、ログに記録して件数を0にし、エラーにしません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 操作者の識別子
//
// 戻り値:
//   - *DashboardData: ダッシュボードの情報。目標が無い場合の Goals は空のスライス
//   - error: 目標の取得に失敗した内容
func (s *Service) GetDashboard(ctx context.Context, userID uint) (*DashboardData, error) {
	goals, err := s.goals.FindGoalsByEarliestDueDate(ctx, userID, earliestGoalLimit)
	if err != nil {
		return nil, fmt.Errorf("期限の早い順の目標の取得に失敗しました: %w", err)
	}
	if goals == nil {
		goals = []GoalSummary{}
	}

	count, err := s.answers.FindTodayAnswerCount(ctx, userID)
	if err != nil {
		// 件数は補助的な表示のため、失敗しても目標は返す。原因はログにしか残らない
		s.logger.ErrorContext(ctx, "当日の解答件数の取得に失敗しました",
			"user_id", userID, "error", err)
		count = 0
	}

	return &DashboardData{Goals: goals, TodayAnswerCount: count}, nil
}
