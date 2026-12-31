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

// IsValid は、宣言済みの値かを返します。
//
// 戻り値:
//   - bool: 宣言済みなら真
func (s TaskStatus) IsValid() bool {
	return s >= TaskStatusNotStarted && s <= TaskStatusCompleted
}

// ParseTaskStatus は、状態の名前を TaskStatus にします。
//
// 引数:
//   - raw: 状態の名前
//
// 戻り値:
//   - TaskStatus: 状態
//   - error: 失敗の内容
//
// エラー:
//   - ErrInvalidTaskStatus: 未知の名前
func ParseTaskStatus(raw string) (TaskStatus, error) {
	for s := TaskStatusNotStarted; s <= TaskStatusCompleted; s++ {
		if s.String() == raw {
			return s, nil
		}
	}

	return 0, ErrInvalidTaskStatus
}
