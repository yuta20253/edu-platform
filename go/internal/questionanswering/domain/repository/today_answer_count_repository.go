package repository

import "context"

// TodayAnswerCountRepository は、利用者の当日の解答件数を扱います。
type TodayAnswerCountRepository interface {
	// Increment は、利用者の当日の解答件数を1加算します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - error: 失敗の内容
	Increment(ctx context.Context, userID uint) error
	// Find は、利用者の当日の解答件数を返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - int: 当日の解答件数。解答が無ければ0
	//   - error: 失敗の内容
	Find(ctx context.Context, userID uint) (int, error)
}
