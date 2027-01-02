package goalmanagement

import (
	"context"

	"github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"
)

// FindUpcomingGoals は、利用者の目標を期限日、識別子の昇順で limit 件まで返します。
//
// 概要:
// 紐づくタスクと単元を含みます。認可は呼び出し側が行います。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - limit: 取得する件数の上限
//
// 戻り値:
//   - []GoalSummary: 目標の一覧
//   - error: 失敗の内容
func (c *Context) FindUpcomingGoals(
	ctx context.Context, userID uint, limit int,
) ([]GoalSummary, error) {
	goals, err := c.goals.FindUpcomingByUserID(ctx, userID, limit)
	if err != nil {
		return nil, err
	}

	units, err := c.units.FindUnitsByIDs(ctx, application.TaskUnitIDs(goals))
	if err != nil {
		return nil, err
	}

	return application.NewGoalSummaries(goals, units), nil
}
