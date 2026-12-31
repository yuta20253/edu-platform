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
	if err := attachUnitIDs(db, tasks); err != nil {
		return nil, err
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

// attachUnitIDs は、タスクに紐づく単元の識別子を詰めます。
//
// 概要:
// task_units から1回で取得します。
//
// 引数:
//   - db: DB接続
//   - tasks: 単元の識別子を詰めるタスク
//
// 戻り値:
//   - error: 失敗の内容
func attachUnitIDs(db *gorm.DB, tasks []TaskRef) error {
	if len(tasks) == 0 {
		return nil
	}

	taskIDs := make([]uint, 0, len(tasks))
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.ID)
	}

	var links []struct {
		TaskID uint
		UnitID uint
	}
	err := db.Table("task_units").Select("task_id, unit_id").
		Where("task_id IN ?", taskIDs).Scan(&links).Error
	if err != nil {
		return fmt.Errorf("タスクの単元の取得に失敗しました: %w", err)
	}

	byTask := make(map[uint][]uint, len(tasks))
	for _, link := range links {
		byTask[link.TaskID] = append(byTask[link.TaskID], link.UnitID)
	}
	for i := range tasks {
		tasks[i].UnitIDs = byTask[tasks[i].ID]
	}

	return nil
}
