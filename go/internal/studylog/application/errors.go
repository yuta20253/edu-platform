package application

import "errors"

// study-log のエラーです。
var (
	// ErrAlreadyCompleted は、学習ログが完了済みのエラーです。文言はそのままレスポンスになります。
	ErrAlreadyCompleted = errors.New("この学習ログはすでに完了しています")
	// ErrTaskNotFound は、タスクが無いか、操作者のものでないエラーです。
	ErrTaskNotFound = errors.New("タスクが見つかりません")
	// ErrUnitNotFound は、単元がタスクに紐づいていないエラーです。
	ErrUnitNotFound = errors.New("単元が見つかりません")
	// ErrStudyLogNotFound は、条件に一致する学習ログが無いエラーです。
	ErrStudyLogNotFound = errors.New("学習記録が見つかりません")
	// ErrInvalidStudyLogStatus は、状態が許容値の範囲外のエラーです。
	ErrInvalidStudyLogStatus = errors.New("学習ログの状態が正しくありません")
)
