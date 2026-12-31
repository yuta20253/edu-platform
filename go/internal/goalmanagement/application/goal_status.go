// Package application は、goal-management Context のモデル・永続化・判定と、他Contextへの依存を提供します。
package application

// GoalStatus は、目標の状態です。値は goals.status の整数です。
type GoalStatus int

const (
	// GoalStatusNotStarted は未着手です。
	GoalStatusNotStarted GoalStatus = iota
	// GoalStatusInProgress は進行中です。
	GoalStatusInProgress
	// GoalStatusCompleted は完了です。
	GoalStatusCompleted
)

var goalStatusNames = [...]string{
	GoalStatusNotStarted: "not_started",
	GoalStatusInProgress: "in_progress",
	GoalStatusCompleted:  "completed",
}

// IsValid は、宣言済みの値かを返します。
//
// 戻り値:
//   - bool: 宣言済みなら真
func (s GoalStatus) IsValid() bool {
	return s >= GoalStatusNotStarted && s <= GoalStatusCompleted
}

// String は状態の名前を返します。宣言していない値は空文字列です。
func (s GoalStatus) String() string {
	if !s.IsValid() {
		return ""
	}

	return goalStatusNames[s]
}

// ParseGoalStatus は、状態の名前を GoalStatus にします。
//
// 引数:
//   - raw: 状態の名前
//
// 戻り値:
//   - GoalStatus: 状態
//   - error: 失敗の内容
//
// エラー:
//   - ErrInvalidGoalStatus: 未知の名前
func ParseGoalStatus(raw string) (GoalStatus, error) {
	for status, name := range goalStatusNames {
		if name == raw {
			return GoalStatus(status), nil
		}
	}

	return 0, ErrInvalidGoalStatus
}
