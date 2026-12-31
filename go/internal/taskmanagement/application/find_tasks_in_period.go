package application

import (
	"context"
	"time"
)

// FindTasksInPeriod は、期限日が from から to までのタスクを返します。
//
// 概要:
// 両端の日を含み、状態は問いません。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - []TaskSchedule: タスクの一覧
//   - error: 失敗の内容
func (s *Service) FindTasksInPeriod(
	ctx context.Context, userID uint, from, to time.Time,
) ([]TaskSchedule, error) {
	tasks, err := s.tasks.FindByUserIDAndDueDateRange(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}

	schedules := make([]TaskSchedule, 0, len(tasks))
	for _, t := range tasks {
		// 期限日で絞り込んだ結果のため、期限日は必ずある
		schedules = append(schedules, TaskSchedule{
			ID: t.ID, Title: t.Title, DueDate: *t.DueDate.Ptr(), Status: t.Status.String(),
		})
	}

	return schedules, nil
}
