package taskmanagement

import "github.com/yuta20253/edu-platform/go/internal/taskmanagement/application"

// 他Contextと組み立て側へ渡す型です。application の型を再公開します。
type (
	// TaskRef は、タスクの参照です。
	TaskRef = application.TaskRef
	// TaskStatus は、タスクの状態です。
	TaskStatus = application.TaskStatus
	// TaskSchedule は、タスクの予定です。
	TaskSchedule = application.TaskSchedule
	// TaskCountStats は、タスクの総件数と完了件数です。
	TaskCountStats = application.TaskCountStats
	// UnitDirectory は、学習内容を管理する Context への参照です。
	UnitDirectory = application.UnitDirectory
	// StartedUnitDirectory は、解答を管理する Context への参照です。
	StartedUnitDirectory = application.StartedUnitDirectory
	// UnitRef は、タスクに紐づく単元の情報です。
	UnitRef = application.UnitRef
	// UnitIDSet は、単元の識別子の集合です。
	UnitIDSet = application.UnitIDSet
)

// 呼び出し側が指定する、タスクの状態です。
const (
	// TaskStatusNotStarted は未着手です。
	TaskStatusNotStarted = application.TaskStatusNotStarted
	// TaskStatusInProgress は進行中です。
	TaskStatusInProgress = application.TaskStatusInProgress
	// TaskStatusCompleted は完了です。
	TaskStatusCompleted = application.TaskStatusCompleted
)

// 公開操作が返すエラーと、UnitIDSet の生成です。application のものを再公開します。
var (
	// ErrTaskNotFound は、タスクが無いか、操作者のものでないエラーです。
	ErrTaskNotFound = application.ErrTaskNotFound
	// ErrTaskUnitNotLinked は、単元がタスクに紐づいていないエラーです。
	ErrTaskUnitNotLinked = application.ErrTaskUnitNotLinked
	// NewUnitIDSet は、識別子を重複なく持つ UnitIDSet を返します。
	NewUnitIDSet = application.NewUnitIDSet
)
