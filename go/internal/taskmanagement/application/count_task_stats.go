package application

import (
	"context"
	"time"
)

// CountTasks は、利用者のタスクの総件数と完了件数を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//
// 戻り値:
//   - TaskCountStats: 件数
//   - error: 失敗の内容
func (s *Service) CountTasks(ctx context.Context, userID uint) (TaskCountStats, error) {
	return s.tasks.CountStats(ctx, TaskCountCondition{UserID: &userID})
}

// CountTasksByDueDate は、期限日が from から to までのタスクを数えます。
//
// 概要:
// 両端の日を含みます。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - from: 期間の最初の日
//   - to: 期間の最後の日
//
// 戻り値:
//   - TaskCountStats: 件数
//   - error: 失敗の内容
func (s *Service) CountTasksByDueDate(
	ctx context.Context, userID uint, from, to time.Time,
) (TaskCountStats, error) {
	return s.tasks.CountStats(ctx, TaskCountCondition{
		UserID: &userID, DueDateFrom: &from, DueDateTo: &to,
	})
}

// CountTasksForUsers は、利用者たちのタスクの合計を返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userIDs: 利用者の識別子の集合
//
// 戻り値:
//   - TaskCountStats: 件数の合計。userIDs が空の場合は0件
//   - error: 失敗の内容
func (s *Service) CountTasksForUsers(
	ctx context.Context, userIDs []uint,
) (TaskCountStats, error) {
	// 条件が空になって全利用者を数えないように、問い合わせない
	if len(userIDs) == 0 {
		return TaskCountStats{}, nil
	}

	return s.tasks.CountStats(ctx, TaskCountCondition{UserIDs: userIDs})
}
