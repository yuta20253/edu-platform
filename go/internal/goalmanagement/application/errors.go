package application

import "errors"

// goal-management のエラーです。利用者に返すものは、文言がそのままレスポンスになります。
var (
	// ErrInvalidDueDate は、期限日を日付として解釈できないエラーです。
	ErrInvalidDueDate = errors.New("期限は正しい日付を入力してください")
	// ErrInvalidGoalStatus は、状態が許容値の範囲外のエラーです。
	ErrInvalidGoalStatus = errors.New("目標の状態が正しくありません")
)
