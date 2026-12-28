package application

import "errors"

// task-management のエラーです。利用者に返すものは、文言がそのままレスポンスになります。
var (
	// ErrTitleRequired は、タイトルが空のエラーです。
	ErrTitleRequired = errors.New("タイトルを入力してください")
	// ErrTitleTooLong は、タイトルが長すぎるエラーです。
	ErrTitleTooLong = errors.New("タイトルは100文字以内で入力してください")
	// ErrContentRequired は、内容が空のエラーです。
	ErrContentRequired = errors.New("内容を入力してください")
	// ErrDueDateRequired は、期限日が未設定のエラーです。
	ErrDueDateRequired = errors.New("期限を入力してください")
	// ErrInvalidDueDate は、期限日を日付として解釈できないエラーです。
	ErrInvalidDueDate = errors.New("期限は正しい日付を入力してください")
	// ErrPriorityRequired は、優先度が未入力か、定義されていないエラーです。
	ErrPriorityRequired = errors.New("優先度を入力してください")
	// ErrInvalidTaskStatus は、状態が許容値の範囲外のエラーです。
	ErrInvalidTaskStatus = errors.New("タスクの状態が正しくありません")
	// ErrGoalRequired は、目標が指定されていないエラーです。
	ErrGoalRequired = errors.New("目標を入力してください")
	// ErrGoalNotOwned は、指定の目標が無いか、操作者のものでないエラーです。
	ErrGoalNotOwned = errors.New("目標が不正です")
	// ErrDueDateAfterGoalDueDate は、タスクの期限日が目標の期限日より後のエラーです。
	ErrDueDateAfterGoalDueDate = errors.New("期限は目標の期限以前にしてください")
	// ErrUnitNotFound は、指定の単元が存在しないエラーです。
	ErrUnitNotFound = errors.New("単元に不正な値が含まれています")
	// ErrStartedUnitCannotBeRemoved は、学習を開始した単元を外そうとしたエラーです。
	ErrStartedUnitCannotBeRemoved = errors.New("単元のうち学習開始済みのものは削除できません")
	// ErrTaskNotFound は、タスクが無いか、操作者のものでないエラーです。
	ErrTaskNotFound = errors.New("タスクが見つかりません")
	// ErrTaskUnitNotLinked は、単元がタスクに紐づいていないエラーです。
	ErrTaskUnitNotLinked = errors.New("単元がタスクに紐づいていません")
)
