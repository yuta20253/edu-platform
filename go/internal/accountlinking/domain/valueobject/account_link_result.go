package valueobject

import "fmt"

const (
	resultSuccess = "success"
	resultFailed  = "failed"
)

// AccountLinkResult は連携の試行結果です。
type AccountLinkResult struct {
	value string
}

// NewAccountLinkResult は、保存された文字列から AccountLinkResult を返します。
func NewAccountLinkResult(raw string) (AccountLinkResult, error) {
	if raw != resultSuccess && raw != resultFailed {
		return AccountLinkResult{}, fmt.Errorf("連携結果が不正です: %q", raw)
	}

	return AccountLinkResult{value: raw}, nil
}

// NewAccountLinkResultSuccess は成功の AccountLinkResult を返します。
func NewAccountLinkResultSuccess() AccountLinkResult {
	return AccountLinkResult{value: resultSuccess}
}

// NewAccountLinkResultFailed は失敗の AccountLinkResult を返します。
func NewAccountLinkResultFailed() AccountLinkResult {
	return AccountLinkResult{value: resultFailed}
}

// IsSuccess は、成功かを返します。
//
// 戻り値:
//   - bool: 成功なら真
func (r AccountLinkResult) IsSuccess() bool {
	return r.value == resultSuccess
}

// String は結果の文字列を返します。
func (r AccountLinkResult) String() string {
	return r.value
}
