package application

import "errors"

// goal-management のエラーです。利用者に返すものは、文言がそのままレスポンスになります。
var (
	// ErrInvalidGoalStatus は、状態が許容値の範囲外のエラーです。
	ErrInvalidGoalStatus = errors.New("目標の状態が正しくありません")
)
