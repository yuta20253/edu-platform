package application

import "errors"

// goal-management のエラーです。利用者に返すものは、文言がそのままレスポンスになります。
var (
	// ErrTitleRequired は、タイトルが空のエラーです。
	ErrTitleRequired = errors.New("タイトルを入力してください")
	// ErrDueDateRequired は、期限日が未設定のエラーです。
	ErrDueDateRequired = errors.New("期限を入力してください")
	// ErrGoalNotFound は、目標が無いか、操作者のものでないエラーです。
	ErrGoalNotFound = errors.New("目標が見つかりません")
	// ErrGoalHasActiveTasks は、進行中か完了のタスクがある目標を削除しようとしたエラーです。
	ErrGoalHasActiveTasks = errors.New("進行中または完了のタスクがあるため削除できません")
	// ErrInvalidDueDate は、期限日を日付として解釈できないエラーです。
	ErrInvalidDueDate = errors.New("期限は正しい日付を入力してください")
	// ErrInvalidGoalStatus は、状態が許容値の範囲外のエラーです。
	ErrInvalidGoalStatus = errors.New("目標の状態が正しくありません")
)
