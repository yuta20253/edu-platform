// Package application は、draft-task Context のモデルと永続化、他Contextへの依存を提供します。
package application

//go:generate go run golang.org/x/tools/cmd/stringer@v0.39.0 -type=DraftTaskStatus -linecomment -output=draft_task_status_string.go

// DraftTaskStatus は、下書きタスクの状態です。値は draft_tasks.status の整数です。
type DraftTaskStatus int

const (
	// DraftTaskStatusNotStarted は未着手です。
	DraftTaskStatusNotStarted DraftTaskStatus = iota // not_started
	// DraftTaskStatusInProgress は進行中です。
	DraftTaskStatusInProgress // in_progress
	// DraftTaskStatusCompleted は完了です。
	DraftTaskStatusCompleted // completed
)

// IsValid は、宣言済みの値かを返します。
//
// 戻り値:
//   - bool: 宣言済みなら真
func (i DraftTaskStatus) IsValid() bool {
	return i >= DraftTaskStatusNotStarted && i <= DraftTaskStatusCompleted
}
