// Package goalmanagement は、生徒の学習目標を扱う goal-management Context です。
package goalmanagement

import "github.com/yuta20253/edu-platform/go/internal/goalmanagement/application"

// 組み立て側と他Contextへ渡す型です。application の型を再公開します。
type (
	// TaskDirectory は、タスクを管理する Context への参照です。
	TaskDirectory = application.TaskDirectory
	// TaskStatusSet は、目標に紐づくタスクの状態の集まりです。
	TaskStatusSet = application.TaskStatusSet
)
