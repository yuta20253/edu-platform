package application

import "errors"

// draft-task のエラーです。利用者に返すものは、文言がそのままレスポンスになります。
var (
	// ErrGoalRequired は、目標が未指定のエラーです。
	ErrGoalRequired = errors.New("目標を入力してください")
	// ErrGoalNotOwned は、目標が操作者のものでないエラーです。
	ErrGoalNotOwned = errors.New("目標が不正です")
	// ErrTitleRequired は、タイトルが空のエラーです。
	ErrTitleRequired = errors.New("タイトルを入力してください")
	// ErrTitleTooLong は、タイトルが長すぎるエラーです。
	ErrTitleTooLong = errors.New("タイトルは100文字以内で入力してください")
	// ErrContentRequired は、内容が空のエラーです。
	ErrContentRequired = errors.New("内容を入力してください")
	// ErrContentTooLong は、内容が長すぎるエラーです。
	ErrContentTooLong = errors.New("内容は10000文字以内で入力してください")
	// ErrMemoTooLong は、メモが長すぎるエラーです。
	ErrMemoTooLong = errors.New("メモは10000文字以内で入力してください")
	// ErrPriorityRequired は、優先度が未指定のエラーです。
	ErrPriorityRequired = errors.New("優先度を入力してください")
	// ErrInvalidPriority は、優先度が許容値の範囲外のエラーです。
	ErrInvalidPriority = errors.New("優先度は一覧にありません")
	// ErrDueDateRequired は、期限日が未設定のエラーです。
	ErrDueDateRequired = errors.New("期限を入力してください")
	// ErrInvalidDueDate は、期限日を日付として解釈できないエラーです。
	ErrInvalidDueDate = errors.New("期限は正しい日付を入力してください")
	// ErrUnitNotFound は、指定した単元が存在しないか、重複しているエラーです。
	ErrUnitNotFound = errors.New("単元に不正な値が含まれています")
	// ErrInvalidDraftTaskStatus は、状態が許容値の範囲外のエラーです。
	ErrInvalidDraftTaskStatus = errors.New("下書きタスクの状態が正しくありません")
	// ErrDraftTaskNotFound は、下書きタスクが無いか、操作者のものでないエラーです。
	ErrDraftTaskNotFound = errors.New("下書きタスクが見つかりません")
)
