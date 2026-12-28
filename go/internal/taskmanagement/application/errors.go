package application

import "errors"

// task-management のエラーです。利用者に返すものは、文言がそのままレスポンスになります。
var (
	// ErrInvalidDueDate は、期限日を日付として解釈できないエラーです。
	ErrInvalidDueDate = errors.New("期限は正しい日付を入力してください")
	// ErrPriorityRequired は、優先度が未入力か、定義されていないエラーです。
	ErrPriorityRequired = errors.New("優先度を入力してください")
	// ErrInvalidTaskStatus は、状態が許容値の範囲外のエラーです。
	ErrInvalidTaskStatus = errors.New("タスクの状態が正しくありません")
)
