package repository

import (
	"context"
	"time"
)

// UnitAdminAnswerStats は、単元ごとの解答数・正答数です。
type UnitAdminAnswerStats struct {
	UnitID  uint
	Total   int64
	Correct int64
}

// QuestionAdminAnswerStats は、設問ごとの解答数・正答数です。
type QuestionAdminAnswerStats struct {
	QuestionID uint
	UnitID     uint
	Total      int64
	Correct    int64
}

// UserAdminAnswerStats は、利用者ごとの解答数・正答数です。
type UserAdminAnswerStats struct {
	UserID  uint
	Total   int64
	Correct int64
}

// DateAdminAnswerStats は、日本時間の暦日ごとの解答数・正答数と、解答した利用者の数です。
// Date は、年月日が暦日を表す UTC の0時です。
type DateAdminAnswerStats struct {
	Date            time.Time
	ActiveUserCount int64
	Total           int64
	Correct         int64
}

// AdminAnswerStatsRepository は、管理者向けに解答履歴を集計します。
// 論理削除した解答履歴は除きます。論理削除した問題への解答は、AggregateByQuestion だけが
// 除きます。期間の from から to は日本時間の暦日で、両端の日を含みます。
// unitIDs が nil の場合は単元で絞り込みません。
type AdminAnswerStatsRepository interface {
	// AggregateByUnit は、指定の利用者の解答数・正答数を単元ごとに返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userIDs: 利用者の識別子の一覧
	//   - unitIDs: 絞り込む単元の識別子の一覧
	//   - from: 期間の開始日
	//   - to: 期間の終了日
	//
	// 戻り値:
	//   - []UnitAdminAnswerStats: 単元ごとの解答数・正答数
	//   - error: 失敗の内容
	AggregateByUnit(
		ctx context.Context, userIDs []uint, unitIDs []uint, from, to time.Time,
	) ([]UnitAdminAnswerStats, error)
	// AggregateByQuestion は、指定の利用者の解答数・正答数を設問ごとに返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userIDs: 利用者の識別子の一覧
	//   - unitIDs: 絞り込む単元の識別子の一覧
	//   - from: 期間の開始日
	//   - to: 期間の終了日
	//
	// 戻り値:
	//   - []QuestionAdminAnswerStats: 設問ごとの解答数・正答数
	//   - error: 失敗の内容
	AggregateByQuestion(
		ctx context.Context, userIDs []uint, unitIDs []uint, from, to time.Time,
	) ([]QuestionAdminAnswerStats, error)
	// AggregateByUser は、指定の利用者の解答数・正答数を利用者ごとに返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userIDs: 利用者の識別子の一覧
	//   - unitIDs: 絞り込む単元の識別子の一覧
	//   - from: 期間の開始日
	//   - to: 期間の終了日
	//
	// 戻り値:
	//   - []UserAdminAnswerStats: 利用者ごとの解答数・正答数
	//   - error: 失敗の内容
	AggregateByUser(
		ctx context.Context, userIDs []uint, unitIDs []uint, from, to time.Time,
	) ([]UserAdminAnswerStats, error)
	// AggregateByDate は、指定の利用者の解答数・正答数を暦日ごとに返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - userIDs: 利用者の識別子の一覧
	//   - unitIDs: 絞り込む単元の識別子の一覧
	//   - from: 期間の開始日
	//   - to: 期間の終了日
	//
	// 戻り値:
	//   - []DateAdminAnswerStats: 暦日ごとの解答数・正答数
	//   - error: 失敗の内容
	AggregateByDate(
		ctx context.Context, userIDs []uint, unitIDs []uint, from, to time.Time,
	) ([]DateAdminAnswerStats, error)
	// FindUnitIDsAnsweredInPeriod は、期間内に解答がある単元の識別子を重複なく返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - from: 期間の開始日
	//   - to: 期間の終了日
	//
	// 戻り値:
	//   - []uint: 単元の識別子の一覧
	//   - error: 失敗の内容
	FindUnitIDsAnsweredInPeriod(ctx context.Context, from, to time.Time) ([]uint, error)
	// FindUserIDsAnsweredSince は、解答日時が since 以降の解答がある利用者を重複なく返します。
	//
	// 引数:
	//   - ctx: リクエストのコンテキスト
	//   - since: この日時以降の解答を対象にします
	//
	// 戻り値:
	//   - []uint: 利用者の識別子の一覧
	//   - error: 失敗の内容
	FindUserIDsAnsweredSince(ctx context.Context, since time.Time) ([]uint, error)
}
