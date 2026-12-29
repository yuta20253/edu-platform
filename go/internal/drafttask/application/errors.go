package application

import "errors"

// draft-task のエラーです。利用者に返すものは、文言がそのままレスポンスになります。
var (
	// ErrInvalidDueDate は、期限日を日付として解釈できないエラーです。
	ErrInvalidDueDate = errors.New("期限は正しい日付を入力してください")
)
