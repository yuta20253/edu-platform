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
	// forUpdate が真のときは対象の行を排他ロックするため、呼び出し側のトランザクションの内側で呼びます。
	FindTaskStatusesByGoalID(
		ctx context.Context, goalID uint, forUpdate bool,
	) (TaskStatusSet, error)
}

// UnitRef は、タスクに紐づく単元の情報です。
type UnitRef struct {
	ID                uint
	CourseID          uint
	UnitName          string
	CourseLevelNumber int
	CourseLevelName   string
}

// UnitDirectory は、学習内容を管理する Context への参照です。
type UnitDirectory interface {
	// FindUnitsByIDs は、unitIDs の単元の情報を返します。存在しない識別子は含みません。
	FindUnitsByIDs(ctx context.Context, unitIDs []uint) ([]UnitRef, error)
}
