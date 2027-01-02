package application

import "context"

// TaskStatusSet は、目標に紐づくタスクの状態の集まりです。
// 値は not_started・in_progress・completed で、タスクごとに1件です。
type TaskStatusSet []string

// タスクの状態の名前です。
const (
	taskStatusNotStarted = "not_started"
	taskStatusCompleted  = "completed"
)

// TaskDirectory は、タスクを管理する Context への参照です。
type TaskDirectory interface {
	// FindTaskStatusesByGoalID は、目標に紐づくタスクの状態を返します。
	//
	// 概要:
	// forUpdate が真のときは対象の行を排他ロックするため、呼び出し側のトランザクションの内側で呼びます。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - goalID: 目標の識別子
	//   - forUpdate: 対象の行を排他ロックするなら真
	//
	// 戻り値:
	//   - TaskStatusSet: タスクの状態
	//   - error: 失敗の内容
	FindTaskStatusesByGoalID(
		ctx context.Context, goalID uint, forUpdate bool,
	) (TaskStatusSet, error)
}
