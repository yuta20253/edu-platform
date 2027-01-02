package application

import (
	"fmt"

	"gorm.io/gorm"
)

// attachTasks は、目標に紐づくタスクをまとめて取得し、目標ごとに分けて返します。
//
// 引数:
//   - db: DB接続
//   - goals: 目標の一覧
//
// 戻り値:
//   - []GoalWithTasks: 目標とタスクの一覧
//   - error: 失敗の内容
func attachTasks(db *gorm.DB, goals []Goal) ([]GoalWithTasks, error) {
	result := make([]GoalWithTasks, 0, len(goals))
	if len(goals) == 0 {
		return result, nil
	}

	goalIDs := make([]uint, 0, len(goals))
	for _, g := range goals {
		goalIDs = append(goalIDs, g.ID)
	}

	var tasks []TaskRef
	if err := db.Where("goal_id IN ?", goalIDs).Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("目標のタスクの取得に失敗しました: %w", err)
	}

	byGoal := make(map[uint][]TaskRef, len(goals))
	for _, task := range tasks {
		// goal_id で絞り込んでいるため、GoalID は nil にならない
		byGoal[*task.GoalID] = append(byGoal[*task.GoalID], task)
	}
	for i := range goals {
		result = append(result, GoalWithTasks{Goal: &goals[i], Tasks: byGoal[goals[i].ID]})
	}

	return result, nil
}
