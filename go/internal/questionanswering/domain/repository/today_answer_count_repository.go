package repository

import "context"

// TodayAnswerCountRepository は、利用者の当日の解答件数を扱います。
type TodayAnswerCountRepository interface {
	// Increment は、利用者の当日の解答件数を1加算します。
	Increment(ctx context.Context, userID uint) error
	// Find は、利用者の当日の解答件数を返します。解答が無ければ0です。
	Find(ctx context.Context, userID uint) (int, error)
}
