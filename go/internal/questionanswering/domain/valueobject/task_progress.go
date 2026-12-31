package valueobject

// TaskProgress は、解答の状況から見たタスクのあるべき状態です。
type TaskProgress int

const (
	// TaskProgressNotStarted は未着手です。
	TaskProgressNotStarted TaskProgress = iota
	// TaskProgressInProgress は進行中です。
	TaskProgressInProgress
	// TaskProgressCompleted は完了です。
	TaskProgressCompleted
)

// IsValid は、宣言済みの値かを返します。
//
// 戻り値:
//   - bool: 宣言済みなら真
func (p TaskProgress) IsValid() bool {
	return p >= TaskProgressNotStarted && p <= TaskProgressCompleted
}

// String は状態の名前を返します。宣言していない値は空文字列です。
func (p TaskProgress) String() string {
	switch p {
	case TaskProgressNotStarted:
		return "not_started"
	case TaskProgressInProgress:
		return "in_progress"
	case TaskProgressCompleted:
		return "completed"
	}

	return ""
}
