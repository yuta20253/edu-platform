package service

// maxAttempts は、時間枠内に受け付ける試行回数の上限です。
const maxAttempts = 5

// AccountLinkRateLimiter は、連携の試行回数の上限を判定します。
type AccountLinkRateLimiter struct{}

// IsExceeded は、試行回数が上限を超えたかを返します。
//
// 引数:
//   - attemptCount: 今回を含む時間枠内の試行回数
//
// 戻り値:
//   - bool: 超えていれば真
func (r AccountLinkRateLimiter) IsExceeded(attemptCount int) bool {
	return attemptCount > maxAttempts
}
