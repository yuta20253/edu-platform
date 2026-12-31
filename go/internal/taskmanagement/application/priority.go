package application

import "strconv"

// Priority は、タスクの優先度です。値は tasks.priority の整数です。
type Priority int

const (
	// PriorityVeryLow は very_low です。
	PriorityVeryLow Priority = iota + 1
	// PriorityLow は low です。
	PriorityLow
	// PriorityNormal は normal です。
	PriorityNormal
	// PriorityHigh は high です。
	PriorityHigh
	// PriorityVeryHigh は very_high です。
	PriorityVeryHigh
)

var priorityNames = [...]string{
	PriorityVeryLow:  "very_low",
	PriorityLow:      "low",
	PriorityNormal:   "normal",
	PriorityHigh:     "high",
	PriorityVeryHigh: "very_high",
}

// IsValid は、宣言済みの値かを返します。
//
// 戻り値:
//   - bool: 宣言済みなら真
func (p Priority) IsValid() bool {
	return p >= PriorityVeryLow && p <= PriorityVeryHigh
}

// String は優先度の名前を返します。宣言していない値は空文字列です。
func (p Priority) String() string {
	if !p.IsValid() {
		return ""
	}

	return priorityNames[p]
}

// ParsePriority は、優先度の名前か、数字だけの文字列を Priority にします。
//
// 引数:
//   - raw: 優先度の文字列
//
// 戻り値:
//   - Priority: 優先度
//   - error: 失敗の内容
//
// エラー:
//   - ErrPriorityRequired: それ以外の文字列
func ParsePriority(raw string) (Priority, error) {
	// ParseUint は符号や空白を受け付けないため、数字だけの文字列が通る
	if n, err := strconv.ParseUint(raw, 10, 8); err == nil {
		if p := Priority(n); p.IsValid() {
			return p, nil
		}

		return 0, ErrPriorityRequired
	}

	for p := PriorityVeryLow; p <= PriorityVeryHigh; p++ {
		if p.String() == raw {
			return p, nil
		}
	}

	return 0, ErrPriorityRequired
}
