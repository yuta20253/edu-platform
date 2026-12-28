package application

// TaskStatus は、タスクの状態です。値は tasks.status の整数です。
type TaskStatus int

const (
	// TaskStatusNotStarted は未着手です。
	TaskStatusNotStarted TaskStatus = iota
	// TaskStatusInProgress は進行中です。
	TaskStatusInProgress
	// TaskStatusCompleted は完了です。
	TaskStatusCompleted
)

// String は状態の名前を返します。宣言していない値は空文字列です。
func (s TaskStatus) String() string {
	switch s {
	case TaskStatusNotStarted:
		return "not_started"
	case TaskStatusInProgress:
		return "in_progress"
	case TaskStatusCompleted:
		return "completed"
	}

	return ""
}
