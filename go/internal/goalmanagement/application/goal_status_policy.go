package application

import "slices"

// GoalStatusPolicy は、紐づくタスクの状態から目標の状態を決めます。
type GoalStatusPolicy struct{}

// NewGoalStatusPolicy は GoalStatusPolicy を返します。
func NewGoalStatusPolicy() *GoalStatusPolicy {
	return &GoalStatusPolicy{}
}

// Decide は、タスクが1件も無ければ未着手、すべて完了なら完了、
// 未着手でないものがあれば進行中、それ以外は未着手を返します。
func (p *GoalStatusPolicy) Decide(taskStatuses TaskStatusSet) GoalStatus {
	if len(taskStatuses) == 0 {
		return GoalStatusNotStarted
	}

	notCompleted := func(s string) bool { return s != taskStatusCompleted }
	if !slices.ContainsFunc(taskStatuses, notCompleted) {
		return GoalStatusCompleted
	}

	started := func(s string) bool { return s != taskStatusNotStarted }
	if slices.ContainsFunc(taskStatuses, started) {
		return GoalStatusInProgress
	}

	return GoalStatusNotStarted
}
