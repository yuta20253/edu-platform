package application

//go:generate go run golang.org/x/tools/cmd/stringer@v0.39.0 -type=DraftTaskPriority -linecomment -output=draft_task_priority_string.go

// DraftTaskPriority は、下書きタスクの優先度です。値は draft_tasks.priority の整数です。
type DraftTaskPriority int

const (
	// DraftTaskPriorityVeryLow は very_low です。
	DraftTaskPriorityVeryLow DraftTaskPriority = iota + 1 // very_low
	// DraftTaskPriorityLow は low です。
	DraftTaskPriorityLow // low
	// DraftTaskPriorityNormal は normal です。
	DraftTaskPriorityNormal // normal
	// DraftTaskPriorityHigh は high です。
	DraftTaskPriorityHigh // high
	// DraftTaskPriorityVeryHigh は very_high です。
	DraftTaskPriorityVeryHigh // very_high
)

// IsValid は、宣言済みの値かを返します。
//
// 戻り値:
//   - bool: 宣言済みなら真
func (i DraftTaskPriority) IsValid() bool {
	return i >= DraftTaskPriorityVeryLow && i <= DraftTaskPriorityVeryHigh
}
