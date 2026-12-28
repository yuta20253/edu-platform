package application

import (
	"context"
	"time"
)

// CountTasks は、利用者のタスクの総件数と完了件数を返します。
func (s *Service) CountTasks(ctx context.Context, userID uint) (TaskCountStats, error) {
	return s.tasks.CountStats(ctx, TaskCountCondition{UserID: &userID})
}

// CountTasksByDueDate は、期限日が from から to までのタスクを数えます。両端の日を含みます。
func (s *Service) CountTasksByDueDate(
	ctx context.Context, userID uint, from, to time.Time,
) (TaskCountStats, error) {
	return s.tasks.CountStats(ctx, TaskCountCondition{
		UserID: &userID, DueDateFrom: &from, DueDateTo: &to,
	})
}

// CountTasksForUsers は、利用者たちのタスクの合計を返します。userIDs が空の場合は0件です。
func (s *Service) CountTasksForUsers(
	ctx context.Context, userIDs []uint,
) (TaskCountStats, error) {
	// 条件が空になって全利用者を数えないように、問い合わせない
	if len(userIDs) == 0 {
		return TaskCountStats{}, nil
	}

	return s.tasks.CountStats(ctx, TaskCountCondition{UserIDs: userIDs})
}
