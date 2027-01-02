// Package contextadapter は、dashboard の他Contextへの依存を、相手の公開操作で満たします。
package contextadapter

import (
	"context"
	"fmt"

	"github.com/yuta20253/edu-platform/go/internal/dashboard/application"
	"github.com/yuta20253/edu-platform/go/internal/goalmanagement"
)

type goalSummaryDirectory struct {
	goalContext *goalmanagement.Context
}

// NewGoalSummaryDirectory は、goal-management の公開操作を使う GoalSummaryDirectory を返します。
func NewGoalSummaryDirectory(goalContext *goalmanagement.Context) application.GoalSummaryDirectory {
	return goalSummaryDirectory{goalContext: goalContext}
}

// FindUpcomingGoals は、利用者の目標を期限が近い順に limit 件まで返します。
//
// 引数:
//   - ctx: リクエストのコンテキスト
//   - userID: 利用者の識別子
//   - limit: 取得する件数の上限
//
// 戻り値:
//   - []application.GoalSummary: 目標の一覧
//   - error: 失敗の内容
func (d goalSummaryDirectory) FindUpcomingGoals(
	ctx context.Context, userID uint, limit int,
) ([]application.GoalSummary, error) {
	goals, err := d.goalContext.FindUpcomingGoals(ctx, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("goal-managementの目標の取得に失敗しました: %w", err)
	}

	summaries := make([]application.GoalSummary, 0, len(goals))
	for _, g := range goals {
		tasks := make([]application.TaskSummary, 0, len(g.Tasks))
		for _, t := range g.Tasks {
			tasks = append(tasks, toTaskSummary(t))
		}
		summaries = append(summaries, application.GoalSummary{
			ID: g.ID, Title: g.Title, Description: g.Description,
			Status: g.Status, DueDate: g.DueDate, Tasks: tasks,
		})
	}

	return summaries, nil
}

func toTaskSummary(t goalmanagement.TaskSummary) application.TaskSummary {
	units := make([]application.UnitSummary, 0, len(t.Units))
	for _, u := range t.Units {
		units = append(units, application.UnitSummary{
			ID: u.ID, CourseID: u.CourseID, UnitName: u.UnitName,
			Course: application.CourseSummary{
				ID: u.Course.ID, LevelNumber: u.Course.LevelNumber, LevelName: u.Course.LevelName,
			},
		})
	}

	return application.TaskSummary{
		ID: t.ID, UserID: t.UserID, GoalID: t.GoalID, Title: t.Title, Content: t.Content,
		DueDate: t.DueDate, Priority: t.Priority, Status: t.Status,
		CompletedAt: t.CompletedAt, Units: units,
	}
}
