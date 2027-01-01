// Package application は、study-log Context のモデルと永続化、公開操作、他Contextへの依存を提供します。
package application

//go:generate go run golang.org/x/tools/cmd/stringer@v0.39.0 -type=StudyLogStatus -linecomment -output=study_log_status_string.go

// StudyLogStatus は、学習ログの状態です。値は study_logs.status の整数です。
type StudyLogStatus int

const (
	// StudyLogStatusStudying は学習中です。
	StudyLogStatusStudying StudyLogStatus = iota // studying
	// StudyLogStatusCompleted は完了です。
	StudyLogStatusCompleted // completed
)

// IsValid は、宣言済みの値かを返します。
//
// 戻り値:
//   - bool: 宣言済みなら真
func (i StudyLogStatus) IsValid() bool {
	return i >= StudyLogStatusStudying && i <= StudyLogStatusCompleted
}
