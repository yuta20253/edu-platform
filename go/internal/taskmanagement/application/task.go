// Package application は、task-management Context のモデルと永続化、公開操作を提供します。
package application

import "gorm.io/gorm"

// Task は、生徒のタスクです。状態の参照に使う項目だけを持ちます。
type Task struct {
	ID        uint
	GoalID    uint
	Status    TaskStatus
	DeletedAt gorm.DeletedAt
}
