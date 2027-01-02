package repository

import "context"

// AttemptCounter は、連携の試行回数を時間枠ごとに数えます。
type AttemptCounter interface {
	// Increment は、今の時間枠の試行回数を1増やします。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userID: 利用者の識別子
	//
	// 戻り値:
	//   - int: 増やした後の回数
	//   - error: 失敗の内容
	Increment(ctx context.Context, userID uint) (int, error)
}
