package valueobject

// AccountLinkEligibility は、統合の適格性の条件ごとの違反の有無です。
type AccountLinkEligibility struct {
	alreadyUsed          bool
	highSchoolMismatched bool
	hasUsageData         bool
}

// NewAccountLinkEligibility は AccountLinkEligibility を返します。
func NewAccountLinkEligibility(
	alreadyUsed bool,
	highSchoolMismatched bool,
	hasUsageData bool,
) AccountLinkEligibility {
	return AccountLinkEligibility{
		alreadyUsed:          alreadyUsed,
		highSchoolMismatched: highSchoolMismatched,
		hasUsageData:         hasUsageData,
	}
}

// IsEligible は、統合できるかを返します。
//
// 戻り値:
//   - bool: どの条件にも違反していなければ真
func (e AccountLinkEligibility) IsEligible() bool {
	return !e.alreadyUsed && !e.highSchoolMismatched && !e.hasUsageData
}

// IsAlreadyUsed は、統合元が利用開始済みかを返します。
//
// 戻り値:
//   - bool: 利用開始済みなら真
func (e AccountLinkEligibility) IsAlreadyUsed() bool {
	return e.alreadyUsed
}

// IsHighSchoolMismatched は、所属高校が異なるかを返します。
//
// 戻り値:
//   - bool: 異なれば真
func (e AccountLinkEligibility) IsHighSchoolMismatched() bool {
	return e.highSchoolMismatched
}

// HasUsageData は、統合元に利用データがあるかを返します。
//
// 戻り値:
//   - bool: あれば真
func (e AccountLinkEligibility) HasUsageData() bool {
	return e.hasUsageData
}
